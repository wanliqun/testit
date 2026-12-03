package store

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestStoreLifecycle(t *testing.T) {
	dir := t.TempDir()
	s := Store{dir: dir}
	items, err := s.List()
	if err != nil || len(items) != 0 {
		t.Fatalf("initial List = %v, %v", items, err)
	}
	first, err := s.Add("买牛奶")
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.Add("取快递")
	if err != nil {
		t.Fatal(err)
	}
	if first != (Item{ID: 1, Title: "买牛奶"}) || second != (Item{ID: 2, Title: "取快递"}) {
		t.Fatalf("unexpected new items: %v, %v", first, second)
	}
	reopened := Store{dir: dir}
	for i := 0; i < 2; i++ {
		if err := reopened.Complete(first.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Add(" \t "); err == nil {
		t.Fatal("blank title accepted")
	}
	if err := s.Complete(99); err == nil {
		t.Fatal("missing ID accepted")
	}
	first.Done = true
	items, err = s.List()
	if err != nil || !reflect.DeepEqual(items, []Item{first, second}) {
		t.Fatalf("final List = %v, %v", items, err)
	}
}

func TestCorruptFilePreserved(t *testing.T) {
	s := Store{dir: t.TempDir()}
	path := filepath.Join(s.dir, "todos.json")
	original := []byte(`[{"id":1,`)
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(); err == nil {
		t.Fatal("List accepted corrupt data")
	}
	if _, err := s.Add("new item"); err == nil {
		t.Fatal("Add accepted corrupt data")
	}
	if err := s.Complete(1); err == nil {
		t.Fatal("Complete accepted corrupt data")
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(data, original) {
		t.Fatalf("corrupt file changed: %q, %v", data, err)
	}
}

func TestConcurrentProcesses(t *testing.T) {
	if dir := os.Getenv("TODO_TEST_ADD_DIR"); dir != "" {
		s := Store{dir: dir}
		if _, err := s.Add(os.Getenv("TODO_TEST_ADD_TITLE")); err != nil {
			t.Fatal(err)
		}
		return
	}

	s := Store{dir: t.TempDir()}
	titles := []string{"first", "second"}
	for _, title := range titles {
		t.Run(title, func(t *testing.T) {
			t.Parallel()
			cmd := exec.Command(os.Args[0], "-test.run=^TestConcurrentProcesses$")
			cmd.Env = append(os.Environ(), "TODO_TEST_ADD_DIR="+s.dir, "TODO_TEST_ADD_TITLE="+title)
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("child process: %v\n%s", err, output)
			}
		})
	}
	t.Cleanup(func() {
		items, err := s.List()
		if err != nil || len(items) != 2 {
			t.Fatalf("List after concurrent adds = %v, %v", items, err)
		}
		if items[0].ID != 1 || items[1].ID != 2 || items[0].Title == items[1].Title {
			t.Fatalf("unexpected saved items: %v", items)
		}
	})
}

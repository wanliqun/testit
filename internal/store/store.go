package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

type Item struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type Store struct {
	dir string
}

func Open() (Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return Store{}, err
	}
	return Store{dir: filepath.Join(dir, "todo")}, nil
}

func (s Store) List() ([]Item, error) {
	data, err := os.ReadFile(filepath.Join(s.dir, "todos.json"))
	if errors.Is(err, os.ErrNotExist) {
		return []Item{}, nil
	}
	if err != nil {
		return nil, err
	}

	var items []Item
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("decode todos: %w", err)
	}
	if items == nil {
		return nil, errors.New("invalid todos: expected an array")
	}
	previousID := 0
	for _, item := range items {
		if item.ID <= previousID || strings.TrimSpace(item.Title) == "" {
			return nil, errors.New("invalid todos: invalid ID order or empty title")
		}
		previousID = item.ID
	}
	return items, nil
}

func (s Store) Add(title string) (Item, error) {
	if strings.TrimSpace(title) == "" {
		return Item{}, errors.New("title must not be blank")
	}
	var item Item
	err := s.update(func(items []Item) ([]Item, error) {
		item = Item{ID: 1, Title: title}
		if len(items) > 0 {
			item.ID = items[len(items)-1].ID + 1
			if item.ID <= 0 {
				return nil, errors.New("todo IDs exhausted")
			}
		}
		return append(items, item), nil
	})
	if err != nil {
		return Item{}, err
	}
	return item, nil
}

func (s Store) Complete(id int) error {
	return s.update(func(items []Item) ([]Item, error) {
		for i, item := range items {
			if item.ID == id {
				if item.Done {
					return nil, nil
				}
				items[i].Done = true
				return items, nil
			}
		}
		return nil, fmt.Errorf("todo %d does not exist", id)
	})
}

func (s Store) update(change func([]Item) ([]Item, error)) error {
	if err := os.MkdirAll(s.dir, 0700); err != nil {
		return err
	}
	// Keep the lock on a separate file so it survives replacement of the data file.
	lock, err := os.OpenFile(filepath.Join(s.dir, "todos.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	for {
		err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX)
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("lock todos: %w", err)
	}

	items, err := s.List()
	if err != nil {
		return err
	}
	items, err = change(items)
	if err != nil || items == nil {
		return err
	}
	return s.save(items)
}

func (s Store) save(items []Item) error {
	temp, err := os.CreateTemp(s.dir, ".todos-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	defer temp.Close()

	if err := json.NewEncoder(temp).Encode(items); err != nil {
		return err
	}
	if err := temp.Sync(); err != nil {
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), filepath.Join(s.dir, "todos.json"))
}

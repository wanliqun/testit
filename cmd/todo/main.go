package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"todo/internal/store"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	const usage = "usage: todo add <title> | todo list | todo done <id>"
	if len(args) == 0 {
		return errors.New(usage)
	}

	switch args[0] {
	case "add":
		if len(args) != 2 {
			return errors.New("usage: todo add <title>")
		}
		s, err := store.Open()
		if err != nil {
			return err
		}
		_, err = s.Add(args[1])
		return err
	case "list":
		if len(args) != 1 {
			return errors.New("usage: todo list")
		}
		s, err := store.Open()
		if err != nil {
			return err
		}
		items, err := s.List()
		if err != nil {
			return err
		}
		for _, item := range items {
			mark := " "
			if item.Done {
				mark = "x"
			}
			if _, err := fmt.Printf("[%s] %d %s\n", mark, item.ID, item.Title); err != nil {
				return err
			}
		}
		return nil
	case "done":
		if len(args) != 2 {
			return errors.New("usage: todo done <id>")
		}
		id, err := strconv.Atoi(args[1])
		if err != nil || id <= 0 {
			return fmt.Errorf("invalid todo ID %q", args[1])
		}
		s, err := store.Open()
		if err != nil {
			return err
		}
		return s.Complete(id)
	default:
		return errors.New(usage)
	}
}

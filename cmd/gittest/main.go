package main

import (
	"fmt"

	"github.com/davecgh/go-spew/spew"
	"github.com/go-git/go-git/v6" // with go modules enabled (GO111MODULE=on or outside GOPATH)
	"github.com/go-git/go-git/v6/utils/trace"
)

func main() {
	if err := Run(); err != nil {
		fmt.Printf("whoops! error!\n%+v\n", err)
	}
}

func Run() error {

	fmt.Println("hi")
	repo, err := git.PlainOpenWithOptions(".", &git.PlainOpenOptions{})
	if err != nil {
		return fmt.Errorf("could not open: %w", err)
	}

	ref, err := repo.Head()
	if err != nil {
		return fmt.Errorf("could not head: %w", err)
	}

	spew.Dump(ref)

	worktree, err := repo.Worktree()
	if err != nil {
		return fmt.Errorf("could not worktree: %w", err)
	}

	spew.Dump(worktree)

	trace.SetTarget(trace.Internal)

	//	status, err := worktree.StatusWithOptions(git.StatusOptions{Strategy: git.Empty})
	status, err := worktree.Status()
	if err != nil {
		return fmt.Errorf("could not status: %w", err)
	}
	spew.Dump(status)

	return nil
}

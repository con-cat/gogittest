package main

import (
	"fmt"

	"github.com/go-git/go-git/v6" // with go modules enabled (GO111MODULE=on or outside GOPATH)
	"github.com/davecgh/go-spew/spew"
)

func main() {
	if err := Run(); err != nil {
		fmt.Printf("whoops! error!\n%+v\n", err)
	}
}



func Run() error {

	fmt.Println("hi")
	r, err := git.PlainOpen(".")
	if err != nil {
		return fmt.Errorf("could not open: %w", err)
	}

	ref, err := r.Head()
	if err != nil {
		return fmt.Errorf("could not head: %w", err)
	}

	spew.Dump(ref)


	return nil
}

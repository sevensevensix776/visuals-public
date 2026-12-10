// image-gen-go is the Go port of the matching image-gen script. See ../../README.md.
package main

import (
	"os"

	"imagegen/internal/ig"
)

func main() {
	io_ := &ig.IO{Stdout: os.Stdout, Stderr: os.Stderr, Env: os.Getenv}
	if len(os.Args) > 1 && os.Args[1] == "spend" {
		os.Exit(ig.RunSpend(os.Args[2:], io_))
	}
	os.Exit(ig.RunImage(os.Args[1:], io_))
}

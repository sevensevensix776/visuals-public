// image-gen-veo-go is the Go port of the matching image-gen script. See ../../README.md.
package main

import (
	"os"

	"imagegen/internal/ig"
)

func main() {
	os.Exit(ig.RunVeo(os.Args[1:], &ig.IO{Stdout: os.Stdout, Stderr: os.Stderr, Env: os.Getenv}))
}

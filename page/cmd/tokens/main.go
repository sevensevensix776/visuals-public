// Command tokens writes every output of tokens/house.json:
//
//	a SwiftUI Theme+Tokens.swift in an app repo beside this one (optional)
//
// Run it from visuals/page: `go run ./cmd/tokens`. `-check` writes nothing and exits 1 when a file differs.
// `-swift` prints the Swift to stdout (an app repo can diff it in its own test).
// The page CSS has no file: package doc reads house.json at run time.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"visuals/page/tokens"
)

func main() {
	check := flag.Bool("check", false, "fail if an output differs; write nothing")
	swiftOut := flag.Bool("swift", false, "print Theme+Tokens.swift to stdout and exit")
	swiftPath := flag.String("swift-path", "../../cortana/clients/apple/Shared/Theme+Tokens.swift", "where to write Theme+Tokens.swift (skipped if its folder is absent)")
	flag.Parse()

	swift, err := tokens.Swift()
	if err != nil {
		fail(err)
	}
	if *swiftOut {
		fmt.Print(swift)
		return
	}
	stale := false
	write := func(path, want string, optional bool) {
		if _, err := os.Stat(filepath.Dir(path)); err != nil && optional {
			fmt.Fprintf(os.Stderr, "skip %s (folder absent)\n", path)
			return
		}
		have, _ := os.ReadFile(path)
		if string(have) == want {
			fmt.Println("ok     ", path)
			return
		}
		if *check {
			fmt.Println("STALE  ", path)
			stale = true
			return
		}
		if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote  ", path)
	}
	write(*swiftPath, swift, true)
	if stale {
		os.Exit(1)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "tokens:", err)
	os.Exit(1)
}

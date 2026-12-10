package doc

import (
	"os"
	"sync/atomic"
)

// Docket upgrades (Air spacing, Docket bar, section marks, phone compare switch, full-text search, Today home).
// The library default is OFF, so a program that imports this package (Cortana's /docs/view, paper, claudesessions,
// Slack preview, photos-cli) gets the old output byte for byte. Only the `page` command turns them on: its main()
// calls SetNext(true). PAGE_NEXT=1 turns them on anywhere; PAGE_NEXT=0 turns them off everywhere, even in the CLI.

var nextOn atomic.Bool

// SetNext sets the program-wide default for the upgrades. Call it once, at start-up, from a command's main().
func SetNext(on bool) { nextOn.Store(on) }

// Next reports whether the upgrades are on: PAGE_NEXT=0 is always off, PAGE_NEXT=1 is always on, else the SetNext value.
func Next() bool {
	switch os.Getenv("PAGE_NEXT") {
	case "0":
		return false
	case "1":
		return true
	}
	return nextOn.Load()
}

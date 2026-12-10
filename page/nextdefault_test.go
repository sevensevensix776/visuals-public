package main

import (
	"testing"

	"visuals/page/doc"
)

// The library default is off: a program that imports doc without SetNext gets no Docket upgrades and no extra CSS.
func TestLibraryDefaultIsOff(t *testing.T) {
	t.Setenv("PAGE_NEXT", "")
	if doc.Next() {
		t.Fatal("doc.Next() true without SetNext")
	}
	off, _ := doc.CSS()
	t.Setenv("PAGE_NEXT", "1")
	if on, _ := doc.CSS(); len(on) <= len(off) {
		t.Fatal("PAGE_NEXT=1 adds no CSS: the check cannot tell on from off")
	}
	doc.SetNext(true)
	defer doc.SetNext(false)
	t.Setenv("PAGE_NEXT", "0")
	if doc.Next() {
		t.Fatal("PAGE_NEXT=0 does not beat SetNext(true)")
	}
}

// With the CLI default on (SetNext(true)), the gallery head still has no Docket upgrade CSS.
func TestIndexHeadStableWithCLIDefaultOn(t *testing.T) {
	t.Setenv("PAGE_NEXT", "")
	want, err := stableIndexHead()
	if err != nil {
		t.Fatal(err)
	}
	doc.SetNext(true)
	defer doc.SetNext(false)
	got, err := stableIndexHead()
	if err != nil || got != want {
		t.Fatalf("index head changes when the CLI default is on (err %v)", err)
	}
	if on, _ := indexHead(); on == want {
		t.Fatal("indexHead ignores the switch: the check cannot fail")
	}
}

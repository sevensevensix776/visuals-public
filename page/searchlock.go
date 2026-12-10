package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const searchLockWait = 30 * time.Second

// lockSearch takes the advisory lock that guards served/search.json and served/.ft/. Every read-modify-write
// of either (addToSearch, a full rebuild) holds it from first read to last write; without it two concurrent
// `page md` runs lost each other's entries (2026-12-08: 46 of 60 docs kept, words pointing at the wrong page).
// It waits up to searchLockWait, then fails loudly. The lock is not re-entrant: flock on a second descriptor
// of the same file blocks, so a caller that holds it must call the *Locked functions.
func lockSearch(served string) (unlock func(), err error) {
	if err := os.MkdirAll(served, 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(served, ".search.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(searchLockWait)
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return func() { syscall.Flock(int(f.Fd()), syscall.LOCK_UN); f.Close() }, nil
		}
		if err != syscall.EWOULDBLOCK || time.Now().After(deadline) {
			f.Close()
			return nil, fmt.Errorf("search index lock %s: not acquired in %s: %w", f.Name(), searchLockWait, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

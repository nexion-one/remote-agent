package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestScanWorktreeStopsAtTheLimit(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 30; i++ {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("f%02d.txt", i)), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	entries, truncated := scanWorktreeLimited(root, false, 50, 10)
	if len(entries) != 10 || !truncated {
		t.Fatalf("got %d entries, truncated=%v; want 10, true", len(entries), truncated)
	}
	entries, truncated = scanWorktreeLimited(root, false, 50, 100)
	if len(entries) != 30 || truncated {
		t.Fatalf("got %d entries, truncated=%v; want 30, false", len(entries), truncated)
	}
}

package handlers

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTailFileReturnsRequestedLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "panel.log")
	if err := os.WriteFile(path, []byte("one\ntwo\nthree\nfour\n"), 0600); err != nil {
		t.Fatal(err)
	}

	got, err := tailFile(path, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got != "three\nfour" {
		t.Fatalf("unexpected tail: %q", got)
	}
}

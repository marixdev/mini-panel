package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSiteDiskUsage(t *testing.T) {
	home := t.TempDir()
	before, cut := siteDiskUsage(home)
	if cut || before < 0 {
		t.Fatalf("empty home: bytes=%d cut=%v", before, cut)
	}
	file := filepath.Join(home, "sparse file")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	const size = 1024 * 1024
	err = f.Truncate(size)
	closeErr := f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	after, cut := siteDiskUsage(home)
	if cut || after-before < size {
		t.Fatalf("sparse file: before=%d after=%d cut=%v", before, after, cut)
	}
	if n, cut := siteDiskUsage(filepath.Join(home, "missing")); !cut || n != 0 {
		t.Fatalf("missing home: bytes=%d cut=%v", n, cut)
	}
}

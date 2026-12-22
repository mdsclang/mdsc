package compiler

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGoldenBasic(t *testing.T) {
	in := filepath.Join("..", "..", "testdata", "basic.mds")
	golden := filepath.Join("..", "..", "testdata", "basic.md.golden")

	got, err := CompileFile(in)
	if err != nil {
		t.Fatalf("CompileFile failed: %v", err)
	}

	wantBytes, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	want := string(wantBytes)

	if got != want {
		t.Fatalf("output mismatch:\n--- GOT ---\n%s\n--- WANT ---\n%s", got, want)
	}
}

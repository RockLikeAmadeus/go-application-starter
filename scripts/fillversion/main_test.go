package main_test

import (
	"os"
	"path/filepath"
	"testing"

	fillversion "github.com/RockLikeAmadeus/go-application-starter/scripts/fillversion"
)

func TestRunWritesTheTemplateWithEveryVersionPlaceholderFilledInAndMakesItsFolder(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "info.json")
	out := filepath.Join(dir, "bin", "windows", "info.json")
	if err := os.WriteFile(in, []byte("a @VERSION@.0 b @VERSION@\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := fillversion.Run(in, out, "1.2.3"); err != nil {
		t.Fatalf("Run: %v", err)
	}

	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if want := "a 1.2.3.0 b 1.2.3\n"; string(got) != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestRunFailsWhenTheTemplateIsMissing(t *testing.T) {
	dir := t.TempDir()
	if err := fillversion.Run(filepath.Join(dir, "none"), filepath.Join(dir, "out"), "1.2.3"); err == nil {
		t.Error("Run succeeded without a template, want an error")
	}
}

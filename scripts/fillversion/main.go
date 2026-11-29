// Command fillversion writes a copy of a template file with every @VERSION@
// in it replaced by the given version, making the output's folder first. It is
// the step of the Windows desktop build that fills the version into
// build/desktop/windows/info.json, written in Go so that it runs the same on
// every OS, with none of the tools (sed) that Task's own shell lacks.
package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

// Run reads the template at in and writes it to out, with @VERSION@ replaced
// by version.
func Run(in, out, version string) error {
	data, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	data = bytes.ReplaceAll(data, []byte("@VERSION@"), []byte(version))
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	return os.WriteFile(out, data, 0o644)
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: fillversion <template> <output> <version>")
		os.Exit(2)
	}
	if err := Run(os.Args[1], os.Args[2], os.Args[3]); err != nil {
		fmt.Fprintln(os.Stderr, "fillversion:", err)
		os.Exit(1)
	}
}

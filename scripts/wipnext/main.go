// Command wipnext prints what a cycle needs from the task lists in docs/wip/:
// the links, decisions and open tasks, without the finished tasks or the
// plan-change log. It is the wip:next task in the Taskfile, written in Go so
// that it runs the same on every OS, with none of the tools (awk) that Task's
// own shell lacks.
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"strings"
)

const wipGlob = "docs/wip/*.md"

var (
	heading      = regexp.MustCompile(`^## `)
	planLog      = regexp.MustCompile(`Changes to the plan`)
	finishedTask = regexp.MustCompile(`^(- |[0-9]+[a-z]*\. )\[x\]`)
	taskDetail   = regexp.MustCompile(`^\s+\S`)
)

// Run prints each of the named files, or every docs/wip/*.md when none is
// named, under a "== path" line. A file that doesn't exist prints "No feature
// in progress." instead, as does having no file at all. fsys is rooted at the
// repository, so paths use slashes (backslashes are accepted).
func Run(fsys fs.FS, files []string, w io.Writer) error {
	if len(files) == 0 {
		var err error
		if files, err = fs.Glob(fsys, wipGlob); err != nil {
			return err
		}
		if len(files) == 0 {
			_, err = fmt.Fprintln(w, "No feature in progress.")
			return err
		}
	}
	for _, file := range files {
		file = strings.ReplaceAll(file, "\\", "/")
		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			if _, err := fmt.Fprintln(w, "No feature in progress."); err != nil {
				return err
			}
			continue
		}
		if _, err := fmt.Fprintln(w, "== "+file); err != nil {
			return err
		}
		if err := filter(bytes.NewReader(data), w); err != nil {
			return err
		}
	}
	return nil
}

// filter copies r to w, leaving out the "Changes to the plan" section and the
// finished tasks (a "- [x]" or "1. [x]" line and the indented lines under it).
func filter(r io.Reader, w io.Writer) error {
	skipSection, skipTask := false, false
	scanner := bufio.NewScanner(r)
	scanner.Buffer(nil, 1<<20)
	for scanner.Scan() {
		line := scanner.Text()
		if heading.MatchString(line) {
			skipSection, skipTask = planLog.MatchString(line), false
		}
		if skipSection {
			continue
		}
		if finishedTask.MatchString(line) {
			skipTask = true
			continue
		}
		if skipTask && taskDetail.MatchString(line) {
			continue
		}
		skipTask = false
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func main() {
	if err := Run(os.DirFS("."), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "wipnext:", err)
		os.Exit(1)
	}
}

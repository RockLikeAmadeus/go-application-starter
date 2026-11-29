package main_test

import (
	"bytes"
	"testing"
	"testing/fstest"

	wipnext "github.com/RockLikeAmadeus/go-application-starter/scripts/wipnext"
)

const sample = `# Feature

- Backlog: TODO.md

## Decisions
- A decision.
  Its second line.

## Tasks
- [x] Done task
  - its detail
	- tabbed detail
- [ ] Open task
  - its detail
- [x] Another done
- [ ] Next open

## Changes to the plan
- dropped task 4
`

const want = `== docs/wip/a.md
# Feature

- Backlog: TODO.md

## Decisions
- A decision.
  Its second line.

## Tasks
- [ ] Open task
  - its detail
- [ ] Next open

`

func run(t *testing.T, fsys fstest.MapFS, files []string) string {
	t.Helper()
	var out bytes.Buffer
	if err := wipnext.Run(fsys, files, &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestRunLeavesOutFinishedTasksAndThePlanChangeLog(t *testing.T) {
	fsys := fstest.MapFS{"docs/wip/a.md": {Data: []byte(sample)}}

	if got := run(t, fsys, []string{"docs/wip/a.md"}); got != want {
		t.Errorf("output:\n%q\nwant:\n%q", got, want)
	}
}

func TestRunWithNoFilesTakesEveryWipFile(t *testing.T) {
	fsys := fstest.MapFS{
		"docs/wip/b.md": {Data: []byte("- [ ] B\n")},
		"docs/wip/a.md": {Data: []byte("- [ ] A\n")},
	}

	got := run(t, fsys, nil)

	if want := "== docs/wip/a.md\n- [ ] A\n== docs/wip/b.md\n- [ ] B\n"; got != want {
		t.Errorf("output %q, want %q", got, want)
	}
}

func TestRunSaysSoWhenThereIsNoFeatureInProgress(t *testing.T) {
	if got, want := run(t, fstest.MapFS{}, nil), "No feature in progress.\n"; got != want {
		t.Errorf("no files: %q, want %q", got, want)
	}
	if got, want := run(t, fstest.MapFS{}, []string{"docs/wip/gone.md"}), "No feature in progress.\n"; got != want {
		t.Errorf("missing file: %q, want %q", got, want)
	}
}

func TestRunAcceptsWindowsPathSeparators(t *testing.T) {
	fsys := fstest.MapFS{"docs/wip/a.md": {Data: []byte("- [ ] A\n")}}

	got := run(t, fsys, []string{`docs\wip\a.md`})

	if want := "== docs/wip/a.md\n- [ ] A\n"; got != want {
		t.Errorf("output %q, want %q", got, want)
	}
}

func TestRunLeavesOutNumberedFinishedTasksAndTheirNotes(t *testing.T) {
	const numbered = `# Feature

## Tasks
1. [x] Done task
   - its note
3b. [x] Done lettered
   - Red: a note
9e. [ ] Open task
   - its note
12. [x] Done two digits
13. [ ] Next open
`
	const wantNumbered = `== docs/wip/a.md
# Feature

## Tasks
9e. [ ] Open task
   - its note
13. [ ] Next open
`
	fsys := fstest.MapFS{"docs/wip/a.md": {Data: []byte(numbered)}}

	if got := run(t, fsys, []string{"docs/wip/a.md"}); got != wantNumbered {
		t.Errorf("output:\n%q\nwant:\n%q", got, wantNumbered)
	}
}

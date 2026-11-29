# Make `task check` pass on Windows

- Backlog: TODO.md §1 "Make `task check` pass on Windows" (its "Agreed 2026-11-25" line).
- Spec: SPEC.md §4.10 "Tell when the server is ready", the sentence on `@removes-data-folder` scenarios and Windows.
- Scenarios: no new ones. The three that remove the data folder are tagged `@removes-data-folder`: two in [`features/readiness.feature`](../../features/readiness.feature) and one in [`features/sqlite-storage.feature`](../../features/sqlite-storage.feature).

## Decisions (agreed 2026-11-25)
- **No `@wip` scenarios.** The feature changes how the tests run on Windows, not what the product does. The outer proof is the Windows run itself: `task test:go` and `task accept` failed on Windows on 2026-11-25 (the failures are below, under each task), and the feature is done when `task check` passes on Windows and the widened `go-windows` CI job is green. The docs-and-finish task has no `@wip` tags to remove.
- **Tests that remove a data folder the app holds open are skipped on Windows,** with the reason given. Windows refuses to delete an open file, so the situation can't be set up, and Linux CI still proves the behaviour. In Go, `t.Skip` on `runtime.GOOS == "windows"`. In Godog, the server driver leaves out `@removes-data-folder` on Windows, the way it leaves out `@postgres` without a database (`driversFor` in `test/acceptance/drivers.go`). The tag names what the scenarios do, not the OS (`naming.md`).
- **Every other failure is fixed, not skipped,** unless the thing it checks doesn't exist on Windows (Unix file modes). Then the check is skipped on Windows, with the reason, and the rest of the test still runs.
- **The token file's privacy on Windows** comes from the settings folder (`%AppData%\starter`), which Windows lets only the user (and administrators) read. Go's file modes mean little there (a mode is 666 or 444). So the mode checks skip on Windows, and the docs say where the privacy comes from. Check it by hand with `icacls` before saying so.
- **`task check` skips `e2e:terminal` on Windows and says so** (per-command `platforms:` in the Taskfile), rather than stopping. This is developer output, not user-facing text.
- **CI:** the existing `go-windows` job (today only the jsonfile tests) grows to run what `task test:go` and `task accept` run, with `-race`. The race detector needs cgo and a 64-bit C compiler; check whether `windows-latest` has one (MinGW `gcc`) before adding a setup step. Postgres tests skip there, since Windows runners can't start Linux service containers, and the Linux job covers them. Lint, Vitest, browser e2e, and terminal journeys stay Linux only.
- No client work: nothing a user sees changes.

## Tasks
1. [x] Acceptance drivers: on Windows, the server driver leaves out `@removes-data-folder` scenarios, and elsewhere it runs them. `driversFor` takes the OS, and a case in `drivers_test.go` covers each. Proof: `task accept` on Windows has no failing `server` scenario.
   - Failing on Windows: `TestFeatures/server`, 3 scenarios (`unlinkat …\.lock` or `data.db`: "The process cannot access the file because it is being used by another process").
   - Red: `TestServerDriverLeavesOutScenariosThatRemoveTheDataFolderOnlyOnWindows` failed on `windows`: tags `@server`, want `@server && ~@removes-data-folder`.
   - Green: `driversFor` takes the OS and adds `~@removes-data-folder` to the server driver's tags on Windows; `acceptance_test.go` passes `runtime.GOOS`.
   - Refactor: `driversFor`'s comment and `.claude/rules/testing.md` say why; the code needed nothing more.
2. [x] Skip the Go tests that remove an open data folder on Windows, with the reason: `TestServerIsNotReadyOnceItsDataFolderIsRemoved` (`cmd/server`), `TestOpenIsNotReadyOnceTheDataFolderIsRemoved` (`desktop`), `TestStoreIsReadyUntilItsDataFolderIsRemoved` (`sqlite`), and `TestNewEmbedded_IsNotReadyOnceTheDataFolderIsRemoved` (`bootstrap`, both subtests). Consider one small test helper for the skip if four copies of the reason read badly.
   - Red: `TestSkipWhereOpenFilesCannotBeRemovedSkipsOnlyOnWindows` (`testsupport`) failed: skipped = false on windows, want true.
   - Green: `testsupport.SkipWhereOpenFilesCannotBeRemoved(t)` skips on Windows; the four tests call it first.
   - Refactor: nothing to change.
3. [x] A failed start of `NewEmbedded` closes the storage it opened: `TestOpenUsesTheSettingsFilesPlansFile` (`desktop`) left `.lock` open because `NewEmbedded` returned its plans-file error with the store still open (a real leak, hidden on Unix).
   - Red: `TestNewEmbedded_ClosesItsStorageWhenTheStartFails` (`bootstrap`, jsonfile and sqlite) failed: `RemoveAll` of the data folder hit `.lock` / `data.db` in use.
   - Green: `NewEmbedded` calls `a.Close()` when `entitlementsProviderFor` fails; the desktop test passes too.
   - Refactor: nothing to change.
3b. [x] `TestNewBilling_WithSignInOnChangesAPlanThatTheAppsEntitlementsShow` (`bootstrap`, `-tags devsignin`) closes the storage `NewBilling` opened. The billing service it returns hides the `App`, so nothing can close it: look for a way (for example `NewBilling` also returning a close function, used by `starter admin set-plan`).
   - Failing: `TempDir RemoveAll cleanup: unlinkat ……002data.db02data.db`.
   - Red: the test asserts the billing service is an `io.Closer` and closes it in cleanup; failed "has no Close" and TempDir RemoveAll on `data.db`.
   - Green: `NewBilling` returns a `closableBilling` (an `io.Closer` closing the App). The CLI side is 3c.
   - Refactor: nothing to change.
3c. [x] `starter admin set-plan` closes the billing service's storage when it is an `io.Closer`, with a cli unit test using a fake `BillingFactory` whose service records `Close`.
   - Red: `TestAdminSetPlanClosesTheBillingServiceWhenItCanBeClosed` (`cli`) failed: the billing service was left open.
   - Green: `set-plan` defers `Close` when the billing service is an `io.Closer`.
   - Refactor: nothing to change.
4. [x] `TestWriteMarkReplacesTheOldFileRatherThanWritingOverIt` (`syncedfolder`) proves the replacement in a way that holds on Windows too. `os.SameFile` reads identity when called there, so comparing two `os.Stat` results can't tell. For example, hold the old file open and check it still reads the old mark, if Windows allows the rename over it.
   - Failing: `devicemarks_test.go:162: the mark was written over in place…` (a false alarm).
   - No red, no green: the test passes on Windows once its old file is statted through an open handle (`statThroughHandle`), which reads the file identity at once. Shown able to fail by making `WriteMark` write in place. Refactor: nothing to change.
5. [x] `tokenstore` file tests: the mode checks skip on Windows, with the reason, and the rest of each test still runs: `TestFile_KeepsEachServersTokenApartInAPrivateFileUnderItsNormalisedAddress` and `TestFile_MakesAnExistingWiderFilePrivateWhenItSavesATokenInIt`.
   - Failing: `file mode = 666; want 600`.
   - No red, no green: the test already failed on Windows (`file mode = 666; want 600`), and now passes through `requirePrivateMode`, which skips the mode check on Windows. Refactor: nothing to change.
6. [x] `TestRenameFileRewritesAndMovesAFile` (`scripts/internal/project`): the executable-bit check skips on Windows, which has none, and the rest still runs.
   - Failing: `cmd/zenith/run.sh mode = -rw-rw-rw-, want -rwxr-xr-x`.
   - No red, no green: the test already failed on Windows (the mode above), and now skips the mode check there. Refactor: nothing to change.
7. [x] `TestLoginSaysWhoIsSignedInAndWhereTheTokenIsKept` (`cli`) fakes the browser in a way that runs on Windows. Today it's a `#!/bin/sh` script using `curl`, which Windows can't start, so the sign-in waits forever and the package times out after 10 minutes. For example, the test binary as the browser (Go's helper-process pattern), or an opener the test passes in. Check other tests that set `BROWSER` the same way.
   - Failing: `panic: test timed out after 10m0s`, in its `credential_store` subtest.
   - No red, no green: the test already hung on Windows (timeout above), and now uses an opener the test passes to `NewRootCmd` (it requests the address itself), with its token folder from `computer(settings)`. Shown able to fail by an opener that follows a wrong address. No production change; `BROWSER` is set nowhere else in `cli` tests (`browsersignin/opener_test.go` tests the opener itself). Refactor: nothing to change.
8. [x] `TestInfoNamesTheSettingsFile` (`cli`), "none, when the default one can't be created": make the settings folder unusable in a way that holds on Windows, where `chmod 0o500` doesn't stop creating files. For example, a file where the folder should be.
   - Failing: the output names `…\starter\config.toml` instead of `Settings file: none`.
   - No red, no green: the test already failed on Windows; it now puts a file where the `starter` folder should be (holds on every OS), so the settings file can't be created. Shown able to fail by leaving the file out. No production change. Refactor: nothing to change.
9. [x] `TestMainRunsInAGitRepository` (`scripts/initproject`) builds the tool with `.exe` on Windows, so it can start it.
   - Failing: `exec: "…initproject": executable file not found in %PATH%`.
   - No red, no green: the test already failed on Windows (above), and now builds to `initproject.exe` there. Shown able to fail by the old name. No production change; no other copy outside `test/terminal`. Refactor: nothing to change.
9b. [x] The lefthook `go-fmt` pre-commit command runs on Windows. Today `gofmt -l {staged_files} | (! grep .) || (…)` stops with "syntax error: unexpected end of file" there, so every commit is refused (task 1 was committed with `--no-verify`, as agreed). For example, a `task` command the hook calls. Check the other hooks in `lefthook.yml` the same way.
   - No unit test (the repo has none for hooks). Proof by hand with `lefthook run pre-commit` and a staged scratch `.go` file: before, `go-fmt` died with "syntax error: unexpected end of file" on both a formatted and an unformatted file; after, the unformatted one fails with "run: task fmt" and the formatted one passes.
   - Fix: new `task fmt:check -- <files>` (runs in Task's own shell) called by the hook. The other hooks (`pnpm exec`, `task test`) have no shell syntax and need nothing.
9c. [x] `task wip:next` runs on Windows. Today it stops with `"awk": executable file not found in $PATH` from PowerShell, as Git for Windows keeps `awk` out of the PATH.
   - Red: `scripts/wipnext` tests (finished tasks and the plan-change log left out, every `docs/wip/*.md` with no argument, `No feature in progress.`, Windows separators) failed against a stub that printed nothing.
   - Green: `wip:next` runs `go run ./scripts/wipnext`, a Go port of the awk filter; its tests join `test:go` and CI. Output matches the old one (numbered `N. [x]` tasks stay unfiltered, as before; only the no-argument header on Windows now uses `/`).
   - Refactor: nothing to change.
9d. [x] The Windows packaging step in `Taskfile.yml` (around line 151) fills the version into `build/desktop/windows/info.json` without `sed`, which Task's shell lacks and PowerShell's PATH leaves out, so it runs from PowerShell. For example a few lines of Go, as `scripts/wipnext` does for `task wip:next`. Check that `task test:package` (or whatever runs the step) still makes the same file.
   - Red: `scripts/fillversion` tests (template filled, output folder made, missing template fails) failed against a stub.
   - Green: `build:desktop:windows` runs `go run ./scripts/fillversion <template> {{.INFO}} <version>` in place of `mkdir -p` and `sed`; its tests join `test:go` and CI. Proof: same bytes as `sed` wrote (`cmp` on `info.json` at 1.2.3). The packaging itself (wails3, makensis) was not run here.
   - Refactor: nothing to change.
9e. [x] `task wip:next` (`scripts/wipnext`) also hides numbered finished tasks (`1. [x]`, `3b. [x]`) and the indented notes under them, as it hides `- [x]`, with a unit test. Today a numbered WIP file such as this one prints every finished task.
   - Red: `TestRunLeavesOutNumberedFinishedTasksAndTheirNotes` failed: `1. [x]`, `3b. [x]` and `12. [x]` tasks and their notes were printed.
   - Green: `finishedTask` in `scripts/wipnext/main.go` matches `- [x]` and `N. [x]` (with letters). Checked on this file: no ticked task, every open one printed.
   - Refactor: nothing to change.
10. [x] Run `task test:go` on Windows from start to finish once tasks 2 to 9 are done, and fix anything they hid. The packages that timed out or stopped early may still hide failures: `cli` timed out at task 7, and `test:go` stopped after its first command. `gen:check`, `lint`, `test:web`, and `e2e` already pass on Windows (2026-11-25).
   - Passed straight away (2026-11-28): all three commands ran (`go test -race`, the `-tags devsignin` bootstrap tests, `./scripts/initproject/`) and exited 0 in 8 s, so no red or green.
   - Refactor: nothing to change.
11. [x] Taskfile: `task check` on Windows skips `e2e:terminal` and says why, instead of stopping. Then `task check` passes on Windows from start to finish.
    - No unit test (a Taskfile has none). Done in `e2e:terminal` itself, with per-command `platforms:` (echo on `windows`, `go test` on `linux` and `darwin`), so `task check` is unchanged and `task e2e:terminal` also skips cleanly. Proved by `task check` on Windows: exit 0 in 75 s, the skip message printed, `task --list` still parses. No refactor needed.
11b. [x] `task test:init` on Windows leaves out the new project's terminal journeys (`go test ./test/terminal/`, in `scripts/initproject/acceptance/acceptance_test.go` around line 306) and says why, as task 11 does for `task check`: they run on Unix only, so on Windows Go finds no files to build ("build constraints exclude all Go files"). Linux CI still runs them. Then `task test:init` passes on Windows.
   - Red: `TestProjectChecksLeaveOutTerminalJourneysOffUnix` (new `projectChecks(goos)`) did not compile. Green: `projectChecks` marks the journeys skipped on Windows, with the reason logged by `t.Log` (shown with `-v`). Proof of the whole: `task test:init -- -v` run on Windows.
12. [x] CI: the `go-windows` job runs the Go unit tests (with `-race`, the `devsignin` tests, and the init tool's tests) and the acceptance tests, as `task test:go` and `task accept` do. Set up a C compiler only if `windows-latest` lacks one. Rename the job's display name. Check the job goes green on the branch.
   - No unit test: a workflow file has none. The proof is the `go-windows` job going green on the branch. Changed `ci.yml`: the job runs the unit, `devsignin`, init tool, and acceptance tests with `-race`, and is renamed "Go on Windows (unit, acceptance)"; `windows-latest` already has `gcc`, so no setup step.
   - Proof: on PR #35 (2026-11-29), "Go on Windows (unit, acceptance)" passed on `86551d0`. The Linux Go job failed on two tests changed earlier in this feature, which 12b and 12c fix.
12b. [ ] `TestInfoNamesTheSettingsFile` ("none, when the default one can't be created", `internal/adapters/cli`) passes on Linux: the settings loader treats a settings file under a path that isn't a folder ("not a directory", `syscall.ENOTDIR`) as no settings file, as Windows already does, so `starter info` says "Settings file: none". Red: a unit test in the loader's package that puts a file where the settings folder should be, failing on Linux CI or WSL (on Windows it passes already). Confirm on PR #35's Linux job.
12c. [ ] `TestRunAcceptsWindowsPathSeparators` (`scripts/wipnext`) passes on Linux: the tool replaces every `\` with `/` on every OS, rather than with `filepath.ToSlash`, which does so only on Windows. The test is the red (it fails on Linux CI). Confirm on PR #35's Linux job.
13. [ ] Docs and finish: `docs/ci-cd.md` (the workflows table says "five jobs" and leaves out `go-windows`; say what the Windows job runs and why, in the doc's style), README Prerequisites (the 64-bit C compiler `-race` needs on Windows, if not there already), the token file's privacy on Windows in `docs/sign-in.md`, and CLAUDE.md's Commands row for `task e2e:terminal` if needed. Tick the TODO.md item with a "Done" note, and delete this file. No `@wip` tags to remove.
   - Checked by hand 2026-11-27 (task 5): `icacls %AppData%\starter` lists only `NT AUTHORITY\SYSTEM`, `BUILTIN\Administrators`, and the user, each with full control, inherited from `AppData\Roaming`.

## Changes to the plan
- 2026-11-25 (task 1): added 9b (the pre-commit `go-fmt` hook fails on Windows, found when committing task 1) and 9c (`task wip:next` needs `awk`, missing on Windows), as `task check` passing doesn't cover them but each cycle needs them.
- 2026-11-25 (task 3): split 3b off (the billing test's store can't be closed through the returned service), as the two tests had different causes.
- 2026-11-25 (task 3b): split 3c off (`starter admin set-plan` closing the service), as no failing test demanded it in 3b.
- 2026-11-28 (task 9c): added 9d (the Windows packaging step uses `sed`, found by 9c), 9e (`task wip:next` shows numbered finished tasks), and 11b (`task test:init` runs the Unix-only terminal journeys, found once the `cli` tests passed), as agreed.
- 2026-11-29 (task 12): added 12b and 12c, as PR #35's Linux CI failed on task 8's info test (a file where the settings folder should be reads as "not a directory" on Linux, not as missing) and task 9c's separator test (`filepath.ToSlash` does nothing off Windows). Agreed: the loader treats "not a directory" as no settings file, and the tool converts `\` on every OS.

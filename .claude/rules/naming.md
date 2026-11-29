---
paths:
  - "**/*.go"
  - "**/*.ts"
  - "**/*.tsx"
  - "api/openapi.yaml"
---

# Naming types and values

Name a type after **what its values are**, not after the situation in which they are used.

- **The "is a" test:** for each value the type can hold, "`<value>` is a `<Type>`" must read as a true sentence. `BlockNew` is an `OverLimitBehavior` ✓. `BlockNew` is an `OverLimit` ✗: `BlockNew` is something done *when* over the limit, not an over-limit. If the sentence fails, the name describes the situation, so add the noun for what the values actually are (`…Behavior`, `…Policy`, `…Mode`, `…Kind`, `…Status`, `…Reason`). The exception is a type whose package-qualified name reads as English where it's used, in the `FromX` / `ToY` style: `workspace.FromContext{}` ("the workspace, from the context") and `workspace.Local{}` stay as they are, rather than `workspace.ContextResolver{}`.
- **When in doubt, prefer the name that makes the calling code read like English.** Fluent code is the aim: read the call site aloud (`workspace.FromContext{}`, `entitlements.CheckCreate(limitName, count)`, `if feature.IsOn`) and pick the name that makes it a natural sentence, even if it reads less well where it's declared.
- **A field or variable names its role, and its type names its kind.** Context can carry the situation there: `Limit.WhenOver` of type `OverLimitBehavior` reads as "when over: block-new". Don't repeat the context in the field name (`Limit.OverLimitBehavior`), and don't leave it out of the type name (`OverLimit`), because a type is often read with no field next to it (in signatures, maps, tests).
- **Check that a variable reads as a sentence where it is used,** not only where it is declared. Being short isn't a reason to give it a name that describes the wrong thing.
- **Name a boolean as a question it answers:** a variable, field, function, or method that is or returns a `bool` starts with a word like `is`, `has`, `should`, `can`, `was`, or `needs`: `isOver`, `hasAny`, `shouldRun`, `isValid()`, never `over`, `any`, `run`, or `valid()`. The exceptions: Go's `ok` in `v, ok := m[k]`; a function named as a verb question that already reads as yes or no (`keepsDataInAFolder(cfg)`, `matches(sign, name)`, `exists(path)`); and test-table fields such as `want` and `wantErr`.
- **End a number's name with its unit:** a numeric field or variable measured in a specific unit says which one: `heightFt`, `priceDollars`, `weightLbs`, `timeoutSeconds`, never `height`, `price`, `weight`, or `timeout`. An abbreviated unit is fine where it isn't ambiguous: `timeoutMs`, `weightLbs`, but not `distanceM`, which could be miles or metres. The exceptions: a type that already carries the unit, such as Go's `time.Duration`; a plain count of things (`itemCount`, `MaxItemNameLength`); and fields named by a library or generated code.
- **Prefer the longer, descriptive name,** within reason. `validationErr` beats `verr`, `feature` beats `f`, and `item` beats `it`. The wider the scope and the more visible the symbol, the more this matters: a one-line loop body or a method receiver can stay short (`r`, `i`), but a package-level name, a field, a parameter, or a variable used across a function should say what it holds. This also matters more the more potentially ambiguous an abbreviation is (is `conString` the `connectionString` or the `convertedString`?) Don't lengthen a name so far that it repeats its context (see `WhenOver` above). Go's conventional short names are exceptions: `ctx`, `err`, `t`, `w`, and `r` in an HTTP handler, `ok`, method receivers, and test-table fields such as `want`, `got`, and `wantErr`.
- **Name a file after what it holds:** `postgrestest/databases.go`, `testsupport/fakes.go`. Never end a non-test file's name in `test`, which reads as though it holds tests, even when its package is a test-helper package such as `postgrestest`. A file named after its package (`config/config.go`) is fine when it holds that package's main type or entry point.

## Naming functions

Name a function after what calling it gives you, so the call site says it. Which kind of name depends on what the function does:

- **A function that acts is a verb phrase.** It changes something (writes a file, closes a store, sends a request, skips a test) and returns nothing, or only an error: `syncedfolder.WriteMark(dir, device, now)`, `Close`, `SkipWhereOpenFilesCannotBeRemoved(t)`. The verb says what happens, so avoid empty ones such as `handle`, `process`, `do`, and `manage`, which leave the reader to find out from the body.
- **A function that builds something is named after what it builds.** A Go constructor of a type is `New<Type>` (`bootstrap.NewBilling`, `NewRootCmd`). A function that returns another function is named after what the returned function is, ideally its type: `signInFactoryWithFakeBrowser(settings)` returns a `cli.SignInFactory`. Its signature should then name that type rather than spell out the function's signature, so the two agree.
- **A function that works out a value, changing nothing, is named after the value:** `config.AppFolder(env)`, `LocalConfigFile(env)`, `driversFor(t, url, goos)`. Go leaves out `Get`: `Owner()`, not `GetOwner()` ([Effective Go, "Getters"](https://go.dev/doc/effective_go#Getters)). A function that returns a `bool` asks a question, as above.
- **A test helper that fails the test unless something holds starts with `require`:** `requirePrivateMode(t, info)`. It calls `t.Helper()` first, so a failure points at the test's line, not the helper's.

When renaming, use the language server (`gopls rename`, or VS Code's Rename Symbol), then `git grep -nw <OldName>` for the docs, comments, Gherkin, and YAML that it doesn't update.

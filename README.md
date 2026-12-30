# strictgo

An intentionally opinionated Go linter for keeping Go code readable and consistent in the age of AI-driven development. It enforces strict, idiomatic Go conventions that would be impractical to demand from human developers but are inexpensive for coding agents to follow.

Its analyzers focus on simpler control flow, smaller variable scopes, clearer API boundaries, predictable error handling, and idiomatic naming and initialization.

## Install

```sh
go install github.com/strictgo/strictgo/cmd/strictgo@latest
```

## Usage

Run from your Go module:

```sh
strictgo ./...
```

Apply available fixes automatically:

```sh
strictgo -fix ./...
```

Review committed changes relative to a base revision:

```sh
strictgo diff --base main ./...
```

## golangci-lint v2

You can run strictgo's analyzers in golangci-lint v2 as a [module plugin](https://golangci-lint.run/docs/plugins/module-plugins/). Use `github.com/strictgo/strictgo` as the module and `github.com/strictgo/strictgo/golangci` as the import, then enable the `strictgo` linter.

## Analyzers

| Analyzer | What it checks |
|---|---|
| `badname` | Flags local error variables not named `err`, `testing.TB` variables named `t` instead of `tb`, single-letter package variables and local variables spanning more than seven lines from declaration to last use (allowing loop index `i` and nested `j`), redundant `Str`/`Map` suffixes, and generic package or file names using `util`, `utils`, `helper`, `helpers`, or `misc`. |
| `blankparam` | Flags explicit `_` parameters in functions, methods, literals, interfaces, and function types. Suggests collision-safe names, including `ctx` for `context.Context`. |
| `boolswitch` | Prefers `if` statements and early returns over boolean or expressionless `switch` statements. |
| `declnear` | Flags unexported, method-free structs separated from their first explicit function reference by unrelated functions. Initially skips grouped, shared, and test-file types. |
| `declorder` | Enforces ordering within top-level type blocks and places entrypoints before their helpers in tests and files with a sole function backed by a private protocol adapter. Recognizes constructors by `New`/`new` naming conventions or by a free function returning a package-defined concrete type (or pointer), optionally followed by `error`. |
| `errcheck` | Requires `err != nil` comparisons and flags explicit nil error returns inside non-nil error branches. Does not check for ignored error results. |
| `fieldcomment` | Flags leading field comments when at least half of the struct's field declarations lack leading comments. Ignores trailing comments. Diagnostic-only. |
| `forcederef` | Flags explicit pointer dereferences used to satisfy function or method signatures within the same module. |
| `forint` | Flags traditional `for` loops with integer counters. |
| `importname` | Requires lowercase explicit import aliases without underscores and flags redundant aliases. Unaliased imports are ignored. Offers collision-safe fixes; `.` imports are flagged without fixes, while blank (`_`) imports and cgo's `C` import are exempt. |
| `keepflat` | Flags nesting deeper than five blocks within a function. |
| `limitscope` | Flags opportunities to narrow variable scope, such as moving an `err` assignment into the following `if` initializer. |
| `namedreceiver` | Requires a non-blank name for every method receiver, even if it is unused. |
| `nilreceiver` | Flags direct nil comparisons and nil switch cases on method receivers. |
| `nilresult` | For functions returning a pointer or struct alongside an error, expects a nil pointer or zero-value struct on error. |
| `noelse` | Flags unnecessary `else` branches after returning branches, with scope-safe fixes. |
| `nolocalfunc` | Flags anonymous functions assigned to local variables. Prefers named, unexported functions or methods with explicit dependencies; literals used directly as callbacks, goroutines, or deferred calls are allowed. |
| `okcheck` | Flags discarding the boolean result of a `(value, bool)` function call or comma-ok type assertion with `_`. |
| `pkgprefix` | Flags exported package-level names that repeat the package name, such as `http.HTTPClient`. Ignores methods, fields, test files, and `main` packages. Diagnostic-only. |
| `returnstructs` | Flags functions and methods that return interfaces rather than concrete types, with exceptions such as `error` and `any`. |
| `scopesprawl` | Flags files with too many concepts, grouping types/methods, constructors, functional-option families, and exclusively owned private helpers/data/state. Shared private constants do not add concepts. Reports group names; defaults to 5 (`-scopesprawl.limit=N`). Test and generated files are excluded from reporting. |
| `singleassign` | Prefers separate assignments for separate right-hand-side expressions, while allowing swaps, rotations, and `got, want :=` declarations in test files. |
| `singleusestring` | Flags unexported, untyped, single-line string constants with exactly one reference. Skips grouped declarations and package constants that may be used by files excluded from the active build. Only local literal initializers are eligible for fixes. |
| `testingtb` | Recommends `testing.TB` for directly called helpers that do not need `*testing.T`. Preserves test entrypoints, callbacks, and T-specific uses. Diagnostic-only. |
| `zeroinit` | Flags redundant zero-value initializers for local variables of basic types, such as `count := 0` where `var count int` would do. |

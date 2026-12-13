# go-analyzer-no-cross-package-global-assignment

A Go analyzer that reports code giving another package's package-level variable a new value, in every package a program builds except the standard library's.

## What it reports

- **An assignment to another package's variable**, by `=`, an operator assignment, `++` or `--`, or a `range` clause that assigns. This includes assigning a field or element of its storage, as in `lib.S.F = 2` or `lib.Arr[0] = 1`.
- **Taking the address of its storage**, through which code could assign it later:
  - `&lib.V` and `&lib.S.F`;
  - slicing an array it holds, `lib.Arr[:]`;
  - selecting a method with a pointer receiver on it when it isn't a pointer, `lib.Counter.Set()`.

A variable's storage is the variable, with the fields and elements it holds as values. A field or element reached through a pointer, slice or map is another value. Writing to one, as `lib.P.F = 1` and `lib.Sl[0] = 1` do, changes that value and not the variable, so this analyzer doesn't report it.

Code can change a variable's storage only through an expression that names the variable, so reading the syntax finds every way. The exceptions are `unsafe` and `//go:linkname`, which [go-analyzer-no-escape-hatches](https://github.com/ianflanagan1/go-analyzer-no-escape-hatches) reports.

The variables the standard library holds for code to change, such as `flag.Usage`, `http.DefaultClient` and `os.Stdout`, are reported too. A program builds its own `flag.FlagSet` and `http.Client` instead. The standard library's own assignments aren't reported, since its code is the language's own implementation.

## Running

```sh
go get -tool github.com/ianflanagan1/go-analyzer-no-cross-package-global-assignment/cmd/go-analyzer-no-cross-package-global-assignment
go tool go-analyzer-no-cross-package-global-assignment -test=false ./...
```

- **The pattern `./...`** reads the project's own packages. Each first-party dependency runs the analyzer on its own packages in its own checks, and each third-party one is vetted before it is added, so reading dependencies again with `all` would only repeat that work.
- **`-test=false`** leaves out test files, which aren't part of the program.

It reads one build: the platform and build tags it runs with. Run it once for each build the program has.

It exits with status 3 when it reports anything.

## Developing

Run `devbox run -- task setup` once after cloning: it turns on the git
pre-commit hook in `.githooks/`. Before each commit the hook runs `task
pre-commit`, which applies the fixers (formatting, imports, `go mod tidy`),
then runs vet, golangci-lint, the custom analyzers and the unit tests, as
[go-preset-ianf-strict-2](https://github.com/ianflanagan1/go-preset-ianf-strict-2)
gives them, and adds the fixers' changes to the commit. Stage everything
first (`git add -A`): the hook refuses a commit that leaves changes unstaged
or files untracked. `devbox run -- task check` is CI's version: it changes
nothing, and fails where a fixer would change a file. `devbox run -- task
--list` lists the rest.

To run parallel Claude Code sessions, each in its own worktree, start each with
`task agent:start` from the repository root. That needs the agent-worktrees
repository checked out at `~/projects/go/agent-worktrees`; the other tasks work
without it.

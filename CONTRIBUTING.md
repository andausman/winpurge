# Contributing to WinPurge

Thank you for your interest in contributing. This document covers everything you need to get started.

---

## Table of contents

- [Code of conduct](#code-of-conduct)
- [Getting started](#getting-started)
- [Development workflow](#development-workflow)
- [Code standards](#code-standards)
- [Submitting changes](#submitting-changes)
- [Reporting bugs](#reporting-bugs)

---

## Code of conduct

Be respectful. Contributions of all kinds are welcome — bug reports, documentation, code, and ideas.

---

## Getting started

**Prerequisites:**
- Go 1.21 or later
- Windows 10 / 11 (WinPurge is Windows-only; some packages use `//go:build windows`)
- Git

**Setup:**
```
git clone https://github.com/andausman/winpurge
cd winpurge
go mod download
make build
```

Run the binary:
```
.\winpurge.exe
```

---

## Development workflow

```
make build    # compile winpurge.exe
make test     # run tests
make lint     # run go vet
make fmt      # format all Go files
make check    # fmt + lint + test (run before every PR)
make clean    # remove compiled binary
```

---

## Code standards

WinPurge follows standard Go conventions. Read [Effective Go](https://go.dev/doc/effective_go) and the [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments) before contributing.

**Specific rules for this project:**

**Documentation**
- Every exported symbol must have a godoc comment starting with the symbol name.
- Comments explain *why*, not *what*. Code explains what.
- No comments that restate the function name or are more noise than signal.

**Error handling**
- Never silently ignore errors with `_` unless you have documented justification.
- Errors from external I/O (HTTP, file system) must be handled or wrapped with context.

**Context**
- `context.Context` is always the first parameter of any function that accepts one.

**Naming**
- Prefer clarity over brevity. `scanForNodeModules` is better than `scanNM`.
- Unexported helpers don't need godoc but should be named clearly.

**No magic literals**
- Timeouts, thresholds, and depth limits must be named constants or clearly documented local variables.

**Tests**
- New scanner logic should have at least a smoke test covering the happy path.
- Use table-driven tests where possible.

**Dependencies**
- Do not add new dependencies without discussion in an issue first.

---

## Submitting changes

1. Fork the repo and create a branch: `git checkout -b feat/my-feature`
2. Make your changes and run `make check`
3. Commit with a clear message (see format below)
4. Open a pull request against `main` with a description of what changed and why

**Commit message format:**
```
<type>: <short summary in imperative mood>

<optional longer explanation of why, not what>
```

Types: `feat`, `fix`, `refactor`, `docs`, `test`, `chore`

Examples:
```
feat: add Python venv scanner
fix: skip node_modules without parent package.json
docs: clarify safety model in README
```

---

## Reporting bugs

Open a GitHub issue with:
- WinPurge version (`winpurge --version`)
- Windows version
- What you did, what you expected, what happened
- Relevant output or logs from `%APPDATA%\winpurge\purge.log`

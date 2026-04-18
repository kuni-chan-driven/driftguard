# Contributing to DriftGuard

Thank you for your interest in contributing! DriftGuard is in active development — contributions are welcome and appreciated.

---

## Getting Started

1. **Fork** the repository
2. **Clone** your fork:
   ```sh
   git clone https://github.com/<your-username>/driftguard
   cd driftguard
   ```
3. **Install dependencies:**
   ```sh
   go mod tidy
   ```
4. **Build and verify:**
   ```sh
   make build
   ./driftguard --help
   ```

---

## Development Workflow

1. Create a feature branch:
   ```sh
   git checkout -b feat/your-feature-name
   ```
2. Make your changes
3. Run tests:
   ```sh
   make test
   ```
4. Run linter:
   ```sh
   make lint
   ```
5. Commit with a clear message (see below)
6. Push and open a Pull Request

---

## Commit Style

Use [Conventional Commits](https://www.conventionalcommits.org/):

```
feat: add JSON schema inference for arrays
fix: handle null values in nested objects
docs: update README installation steps
test: add unit tests for schema diff
refactor: extract url hashing into baseline pkg
```

---

## Pull Request Guidelines

- **One concern per PR** — keep PRs focused and small
- **Tests required** — new code should have tests
- **Update docs** — if you change behavior, update README/help text
- **Clean history** — squash fixup commits before merge

---

## Project Structure

```
driftguard/
├── main.go              # Entry point
├── cmd/                 # CLI commands (cobra)
│   ├── root.go          # Root command + global flags
│   ├── init.go          # driftguard init
│   ├── check.go         # driftguard check
│   └── watch.go         # driftguard watch
├── pkg/
│   ├── schema/          # JSON schema inference + diffing (core logic)
│   ├── baseline/        # Snapshot storage and loading
│   └── reporter/        # Output formatting (text, JSON, GitHub)
├── Makefile
└── .github/workflows/   # CI/CD
```

---

## Reporting Issues

Open a [GitHub Issue](https://github.com/driven-solutions/driftguard/issues) with:
- DriftGuard version (`driftguard --version`)
- OS + Go version
- Reproduction steps
- Expected vs actual behavior

---

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](LICENSE).

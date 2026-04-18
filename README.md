# DriftGuard

**Detect unintended API changes in production by comparing live traffic against recorded baseline.**

DriftGuard monitors your APIs for schema drift — structural changes in JSON responses that could break clients, integrations, or SLAs. It captures a baseline snapshot of your API's response shape and alerts you the moment something changes.

---

## Features

- 📸 **Snapshot** — Record a baseline of any JSON API endpoint
- 🔍 **Check** — Compare live responses against the baseline
- 👀 **Watch** — Continuously poll and alert on schema drift
- 📊 **Reports** — Human-readable, JSON, or GitHub Actions annotations
- 🚀 **Zero config** — Works with any HTTP JSON API, no agents or proxies

---

## Installation

### Homebrew (macOS / Linux)

```sh
brew install driven-solutions/tap/driftguard
```

### Go Install

```sh
go install github.com/driven-solutions/driftguard@latest
```

### Download Binary

Download from the [releases page](https://github.com/driven-solutions/driftguard/releases) and place the binary in your `$PATH`.

---

## Quick Start

```sh
# 1. Record a baseline
driftguard init https://api.example.com/v1/users

# 2. Check for drift
driftguard check https://api.example.com/v1/users

# 3. Watch continuously (every 60s)
driftguard watch https://api.example.com/v1/users --interval 60
```

---

## Commands

| Command | Description |
|---------|-------------|
| `driftguard init <url>` | Record a baseline snapshot |
| `driftguard check <url>` | Compare live API against baseline |
| `driftguard watch <url>` | Continuously monitor for drift |

### Global Flags

| Flag | Description |
|------|-------------|
| `--config` | Config file path (default: `$HOME/.driftguard.yaml`) |
| `--verbose`, `-v` | Enable verbose output |

---

## Roadmap

- [x] Project scaffold + CLI skeleton (Apr 18)
- [ ] JSON schema inference engine (Apr 19–25)
- [ ] Schema diffing + reporting (Apr 25–30)
- [ ] `init` / `check` / `watch` implementation (Apr 28 – May 1)
- [ ] Homebrew tap + binary releases (May 2)
- [ ] CI/CD integration (GitHub Actions annotation format)
- [ ] Config file support (`~/.driftguard.yaml`)
- [ ] Multiple endpoint monitoring
- [ ] Webhook alerts (Slack, PagerDuty)

---

## Development

```sh
git clone https://github.com/driven-solutions/driftguard
cd driftguard
go mod tidy
make build
./driftguard --help
```

Run tests:

```sh
make test
```

---

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

---

## License

MIT — see [LICENSE](LICENSE)

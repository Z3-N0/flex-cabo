# flex-cabo

[![CI](https://github.com/Z3-N0/flex-cabo/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/Z3-N0/flex-cabo/actions/workflows/ci.yml)
[![Go version](https://img.shields.io/github/go-mod/go-version/Z3-N0/flex-cabo)](go.mod)
[![License](https://img.shields.io/github/license/Z3-N0/flex-cabo)](LICENSE)

A multiplayer Cabo card game for playing with friends in the browser. One Go binary serves the game, stores accounts and stats in SQLite, and can be shared from a home PC through a Cloudflare Tunnel.

> **Status: work in progress.** The project skeleton (config, logging, CI) is in place. The game is not playable yet.

## Planned features

- **Multiplayer rooms:** one deck, up to 6 players. Deck and player counts are data, not code, so larger games can be added later.
- **Accounts:** username and password login. Registration needs an invite code, so a public link doesn't let strangers sign up.
- **Stats:** wins, moves and special moves are recorded in an append-only log in SQLite.
- **Real-time play over WebSockets:** a client that drops reconnects automatically and gets its seat back.
- **Fair simultaneous actions:** when two players act at nearly the same time (e.g. snapping a matching card), the server can compensate for each player's network latency. This lives in a standalone package, `pkg/latency`, so other projects can reuse it.
- **Single binary:** CGO-free, with templates and assets embedded. Copy it anywhere and run it.
- **Hosting from home:** one command starts the server and a Cloudflare quick tunnel, which works even behind CGNAT/DS-Lite where port forwarding isn't possible.
- **Languages:** English, with German planned.

## Quickstart

Requires Go 1.26+.

```sh
git clone https://github.com/Z3-N0/flex-cabo.git
cd flex-cabo
go run .
```

Flags:

| Flag | Default | Description |
|---|---|---|
| `-appconfig` | `config/appconfig.json` | Path to the app config |
| `-infraconfig` | `config/infraconfig.json` | Path to the infra config |
| `-version` | | Print the version and exit |

## Configuration

Two JSON files. Fields missing from a file keep their defaults, and unknown fields are an error, so typos don't go unnoticed.

**`config/appconfig.json`**: how the app behaves.

| Key | Default | Description |
|---|---|---|
| `listenAddr` | `127.0.0.1:8080` | Address to listen on. The default only accepts connections from the same machine, which is all a local Cloudflare Tunnel needs. |
| `sessionTTL` | `168h` | How long a login stays valid (Go duration syntax). |
| `logLevel` | `info` | One of `trace`, `debug`, `info`, `warn`, `error`. |
| `timeouts.readHeader` | `5s` | Max time to read request headers. |
| `timeouts.read` | `15s` | Max time to read a whole request, body included. |
| `timeouts.write` | `15s` | Max time to write a response. |
| `timeouts.idle` | `60s` | How long an idle keep-alive connection stays open. |
| `timeouts.shutdown` | `10s` | On Ctrl+C / SIGTERM, how long to wait for in-flight requests before closing them. |

**`config/infraconfig.json`**: where things live on disk. Relative paths are resolved from the directory you start the program in.

| Key | Default | Description |
|---|---|---|
| `dataDir` | `data` | Where the SQLite database is stored. |
| `logDir` | `logs` | Where log files are written. |

## Logs

Logs go to stdout and to `logs/cabo.log` as JSON lines, via [flexlog](https://github.com/Z3-N0/flexlog). To browse and search them, run the [flexlog viewer](https://github.com/Z3-N0/flexlog#log-viewer):

```sh
flexlog-viewer --path ./logs
```

## Development

Build tasks use [mage](https://magefile.org), pinned as a Go tool, so nothing needs to be installed first:

```sh
go tool mage          # fmt, vet, lint, test: the same checks CI runs
go tool mage -l       # list all targets
go tool mage build    # build ./flex-cabo with the version from git
go tool mage css      # build the stylesheet (the other targets do this first)
```

The stylesheet is built with the [Tailwind CSS](https://tailwindcss.com) standalone CLI. The first run downloads the pinned version (~110 MB) into `.cache/` and checks it against the release's SHA-256 sums. The CSS is compiled into the binary, so a fresh clone needs `go tool mage css` once before plain `go build` or `go test` work.

The Nunito font is licensed under the [SIL Open Font License](internal/web/ui/assets/fonts/OFL.txt).

See [CONTRIBUTING.md](CONTRIBUTING.md) for the workflow.

## License

[Apache-2.0](LICENSE)

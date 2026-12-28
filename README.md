# Ship-Tac-Toe

## Getting started

Ship-Tac-Toe is a Tic-Tac-Toe game implemented in Go with Ebiten.
The project can be played locally or compiled to run in a browser.

## Add your files

Place Go source files in `cmd/` or `internal/`, and Web client resources
in `web/`.

To retrieve the repository files:

```bash
git clone <url-du-depot>
cd ship-tac-toe
```

## Integrate with your tools

The project uses Go modules. Install the dependencies before compiling:

```bash
go mod download
```

## Collaborate with your team

Create a branch for each change:

```bash
git switch -c feature/ma-fonctionnalite
```

Then use the repository's standard code review and merge request process
before integrating your changes.

## Pre-commit and Go linting

The repository uses pre-commit to check formatting, run the tests and run
golangci-lint before a commit. The golangci-lint hook is externalized: pre-commit uses
the [golangci-lint repository](https://github.com/golangci/golangci-lint)
at the pinned `v2.16.0` revision and prepares a dedicated Go environment.
This avoids depending on a golangci-lint binary installed on the
developer's machine for this hook.

Prerequisites:

- Python with `pip`;
- Go;
- Git.

Install pre-commit and activate the repository's hooks:

```bash
python -m pip install pre-commit
pre-commit install
```

The first commit (or `pre-commit run --all-files`) downloads and prepares
the pinned golangci-lint hook. Subsequent executions reuse its pre-commit
environment.

Run the hooks manually:

```bash
pre-commit validate-config
pre-commit run --all-files
```

`.pre-commit-config.yaml` contains three hooks:

- `gofmt`: checks all Go files passed by pre-commit and fails if a file is
  not correctly formatted;
- `go-tests`: runs `go test ./tests/...` on every commit, even if no test
  file is staged, because this check is configured with `always_run: true`;
- `golangci-lint`: runs `golangci-lint run --fix ./...` using the external,
  pinned golangci-lint v2 hook environment. Fixable findings may modify files;
  pre-commit will report and, depending on the hook result, may require the
  modified files to be staged and the commit to be retried.

The linter reads [.golangci.yml](.golangci.yml), whose `version: "2"`
entry requires golangci-lint v2. To verify the configuration and run the
linter without pre-commit:

```bash
golangci-lint config verify
golangci-lint run ./...
```

The local `golangci-lint` binary is not required for the external
pre-commit hook, but is useful for direct local diagnostics. It is possible
that Go needs to download a toolchain or dependencies while the hook
environment is prepared.

To update the pinned hook intentionally:

```bash
pre-commit autoupdate
pre-commit validate-config
pre-commit run --all-files
```

After an update, check that the selected revision is still golangci-lint
v2 and compatible with `.golangci.yml`. Pinning a specific release rather
than a mutable branch keeps hook behavior reproducible.

## Test and Deploy

Compile and test the Go packages with:

```bash
go test ./...
go build ./cmd/client
```

To build the Web client, compile the WebAssembly file locally from the
project root:

```bash
GOOS=js GOARCH=wasm go build -o web/main.wasm ./cmd/client
```

Then serve the `web/` directory:

```bash
go run ./cmd/server -dir web -listen :8080
```

Open `http://localhost:8080` in a browser.

The WebAssembly application is built on a push to `main` and when a
GitHub Release is published. It is deployed to GitHub Pages for a published
Release, or manually from the Actions tab. A push to `main` therefore
validates the WebAssembly build without updating Pages.
Publishing only a Git tag does not run this deployment. Create the tag,
then publish the corresponding GitHub Release (draft releases do not
trigger deployment). The workflow builds the WebAssembly client from
`main` for a branch push and from the release tag for a published Release.

***

# Editing this README

This README describes the project's installation, usage, and local
deployment. When a command or feature changes, update this file while
keeping the existing sections.

## Suggestions for a good README

The following sections identify important information to retain as the
project evolves: description, installation, usage, contribution, and
project status.

## Name

Ship-Tac-Toe

## Description

Ship-Tac-Toe is a Tic-Tac-Toe game developed in Go.
It supports two-player games and games against an AI.

## Badges

No build or coverage badges are currently configured.

## Visuals

The game is displayed in an Ebiten window or in a browser when the
WebAssembly client is compiled.

## Installation

Requirements:

- Go
- A terminal compatible with Bash commands
- A recent web browser for the Web version

From the project root:

```bash
go mod download
```

## Usage

To run the native client directly:

```bash
go run ./cmd/client
```

To run the Web version:

```bash
GOOS=js GOARCH=wasm go build -o web/main.wasm ./cmd/client
go run ./cmd/server -dir web -listen :8080
```

In the game menu, press `1` for a game against the computer or `2` for a
LAN/WebSocket player. Press `R` to reset and `Escape` to quit.

## LAN/WebSocket play

The WebSocket server and static Web client are served by the same Go process:

```bash
GOOS=js GOARCH=wasm go build -o web/main.wasm ./cmd/client
go run ./cmd/server -dir web -listen 0.0.0.0:8080
```

Open two browser instances on `http://<server-address>:8080` with:

- host: `/?role=host`
- guest: `/?role=guest`

When both roles connect, the server starts the LAN session.

A site hosted on GitHub Pages cannot provide this repository's WebSocket
server. An HTTPS page can only connect to a compatible secure WebSocket
(`wss://`) and browsers block insecure `ws://` connections from HTTPS pages.
To test GitHub Pages, deploy a separate WSS relay and pass its URL in the page
query string:

```text
https://<github-pages-site>/ ?role=host&server=wss://<relay-host>
```

The server URL must be URL-encoded when using characters that have a special
meaning in query strings. The local HTTP server URL should be used with
`http://` static hosting and `ws://`, for example `?server=ws://192.168.1.10:8080`.
GitHub Pages alone cannot be used as the WebSocket backend.

## Support

To request help or report a problem, open an issue in the repository's
issue tracker.

## Roadmap

Future improvements may include additional game modes, AI difficulty
options, and a more complete interface.

## Contributing

Contributions are welcome:

1. Create a branch from the main branch.
2. Implement and test your change.
3. Run `go test ./...`.
4. Open a merge request with a clear description.

## Authors and acknowledgment

Project created as part of the ProgEleGo course.

## License

The project license is not yet specified in this repository.

## Project status

The project is under active development.

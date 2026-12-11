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

In the game menu, press `1` for a two-player game or `2` for a game
against the AI. Press `R` to reset and `Escape` to quit.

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

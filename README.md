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

Pushing a Git tag automatically creates or publishes the corresponding
GitHub Release, builds the WebAssembly application from that tag and
deploys it to GitHub Pages. Pushes to branches run tests but do not build
or deploy the WebAssembly site. For example:

```bash
git tag v1.0.0
git push origin v1.0.0
```

If a Release with the same tag already exists, the workflow publishes it
if necessary instead of creating a duplicate.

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

GitHub Pages peut héberger le client Web, mais pas le serveur WebSocket Go.
Pour jouer à distance, il faut donc publier le client sur GitHub Pages et
connecter ce client à un serveur WebSocket accessible via HTTPS/WSS.

### Option locale : serveur + navigateur sur le même réseau

1. Depuis la racine du dépôt, compile le client WebAssembly :

```bash
GOOS=js GOARCH=wasm go build -o web/main.wasm ./cmd/client
```

2. Lance le serveur avec les fichiers Web :

```bash
go run ./cmd/server -dir web -listen localhost:8080
```

3. Ouvre deux fenêtres sur le serveur local :

- Hôte : `http://localhost:8080/?role=host`
- Invité : `http://localhost:8080/?role=guest`

Le serveur lance la session LAN dès que les deux rôles sont connectés.

### Option 1 : Cloudflare Quick Tunnel

Cette option donne au serveur lancé sur ton PC une adresse publique HTTPS,
sans compte Cloudflare, sans certificat à gérer et sans avoir besoin que
l'invité soit sur le même Wi-Fi. L'adresse du tunnel change à chaque
lancement.

1. Installe `cloudflared`.

2. Compile le client puis lance le serveur sur `localhost:8080` :

```bash
GOOS=js GOARCH=wasm go build -o web/main.wasm ./cmd/client
go run ./cmd/server -dir web -listen localhost:8080
```

Le serveur doit être lancé sur `localhost:8080` : le tunnel pointe vers cette
adresse.

3. Dans un autre terminal, lance le tunnel :

```bash
cloudflared tunnel --url http://localhost:8080
```

Cloudflare affiche une adresse HTTPS semblable à :

```text
https://xxxx.trycloudflare.com
```

4. Remplace `https://` par `wss://`. Exemple :

```text
https://xxxx.trycloudflare.com
wss://xxxx.trycloudflare.com
```

Ne construis pas une adresse contenant `wss://https://`. Ouvre ensuite le
jeu GitHub Pages avec le serveur et le rôle hôte :

```text
https://timetheos37.github.io/Ship-Tac-Toe/?server=wss://xxxx.trycloudflare.com&role=host
```

Le lien doit utiliser l'adresse actuelle du tunnel. Si elle change,
remplace-la dans l'URL.

5. Pour l'invité, utilise la même adresse `server` avec `role=guest` :

```text
https://timetheos37.github.io/Ship-Tac-Toe/?server=wss://xxxx.trycloudflare.com&role=guest
```

Le lien peut aussi être généré depuis l'écran d'attente. Vérifie qu'il
contient bien l'adresse `.trycloudflare.com` actuelle.

Laisse ton PC et le serveur allumés pendant la partie. Arrête les processus
avec `Ctrl+C` à la fin.

### Option 2 : Render

Cette option héberge le serveur en ligne, sans avoir à garder ton PC allumé.
Un serveur gratuit Render peut s'endormir après environ 15 minutes sans
activité et prendre environ une minute à se réveiller. Render fournit son
port via la variable d'environnement `PORT` et s'occupe du certificat HTTPS.

1. Connecte le dépôt GitHub à Render.
2. Crée un **Web Service**.
3. Configure le serveur pour écouter sur la variable `PORT`, par exemple :

```bash
go run ./cmd/server -dir web -listen :$PORT
```

4. Une fois le service déployé, récupère son adresse `https://...`.
5. Remplace `https://` par `wss://` pour construire l'adresse WebSocket.
6. Ouvre GitHub Pages avec cette adresse :

```text
https://timetheos37.github.io/Ship-Tac-Toe/?server=wss://ton-service.onrender.com&role=host
```

Pour l'invité, change `role=host` en `role=guest`.

GitHub Pages nécessite toujours une connexion sécurisée `wss://`; une adresse
`ws://` ou une URL locale privée ne fonctionnera pas depuis une page HTTPS.
Une adresse `wss://https://...` est incorrecte : il faut remplacer le préfixe,
pas les concaténer.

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

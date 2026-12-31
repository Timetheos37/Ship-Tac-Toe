# Ship-Tac-Toe

Ship-Tac-Toe est une version de Tic-Tac-Toe développée en Go avec Ebiten.
Le jeu est disponible ici :

**https://ship-tac-toe.tim-sgroi.workers.dev/**

## Jouer

Depuis le menu :

- `1` ou clic sur **Play vs Computer** : partie contre l'ordinateur.
- `2` ou clic sur **Play vs Online Player** : partie en ligne à deux joueurs.

Pour une partie en ligne, l'hôte ouvre une partie puis copie le lien invité
affiché à l'écran. Le code de partie est inclus dans ce lien. Lorsque les
deux joueurs sont connectés, la partie démarre automatiquement.

Le client WebAssembly et le relais WebSocket sont hébergés par Cloudflare.
Chaque partie utilise un Durable Object Cloudflare séparé.

## Règles du Ship-Tac-Toe

Pour placer un cercle (ou une croix), il faut que l'adversaire ne devine pas
où nous souhaitons placer notre symbole. Placer un élément suit donc cette logique :

1. Choisir une case (Try)
2. L'adversaire essaie de deviner (Guess)
3. Si l'adversaire devine, l'élément n'est pas placé et c'est à son tour de jouer.
4. Si l'adversaire ne devine pas, l'élément est placé et c'est à son tour de jouer.

Pour relancer une partie, il suffit de cliquer à quelque part sur l'écran de fin. 

## Développement

Prérequis :

- Go
- Node.js et npm pour Wrangler
- un navigateur récent

Télécharger les dépendances :

```bash
go mod download
```

Exécuter les tests :

```bash
go test ./...
```

Compiler le client WebAssembly :

```bash
GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o web/main.wasm ./cmd/client
```

Lancer le Worker Cloudflare en local :

```bash
npx wrangler dev --local --port 8787
```

Le serveur Go local reste disponible pour tester le relais sans Cloudflare :

```bash
go run ./cmd/server -dir web -listen localhost:8080
```

## Structure

- `cmd/client/` : client native et WebAssembly.
- `cmd/server/` : serveur Go local servant les assets et relayant les messages.
- `internal/` : règles du jeu, bot, réseau, protocole et interface.
- `web/` : client Web, `wasm_exec.js` et WebAssembly.
- `worker/index.js` : Worker Cloudflare et Durable Object de partie.
- `wrangler.jsonc` : configuration Cloudflare.
- `.github/workflows/ci.yml` : tests et déploiement Cloudflare.

## Contrôles

- `R` : réinitialiser la partie.
- `Escape` : quitter.
- `1` : partie contre l'ordinateur.
- `2` : partie en ligne.

## Projet

Projet créé dans le cadre du cours ProgEleGo.
La licence du dépôt n'est pas encore définie.

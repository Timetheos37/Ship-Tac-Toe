#import "template/main.typ": project, notice-ia

#show: project.with(
  // Informations de base
  title: "Ship-Tac-Toe",
  subtitle: "Rapport de projet",
  // Pour un seul auteur, garder la virgule à la fin ("Prénom Nom",)
  authors: ("Axel Roulin", "Timothée Sgroi"), 
  date: datetime.today(),
  cours: "Programation élégante en Go",
  version: "v1.0",
  repo : "https://github.com/Timetheos37/Ship-Tac-Toe/tree/main",
  classe: "I3-RS-p",
  
  // Thème et mise en page
  cover: true,              // Page de garde
  heia: true,               // Theme HEIA-FR (false pour défaut)
  
  // Tables automatiques
  toc: true,                // Table des matières
)

= Introduction

Ship-Tac-Toe reprend Tic-Tac-Toe, mais avec une règle qui change tout :
à chaque tour, le joueur choisit une case secrète, le *Try*, puis l'adversaire
doit deviner cette case, le *Guess*. Si la devinette est bonne, le symbole
n'est pas posé. Sinon, le symbole est posé sur le plateau.

On a gardé le jeu simple : une partie contre l'ordinateur, une partie en ligne
à deux joueurs et un score sur plusieurs manches. Ebitengine gère la fenêtre,
la boucle de jeu et les contrôles. Go garde les règles, le bot, le protocole
et le réseau séparés.

= Organisation du code

Voici notre nouvelle organisation de code qui a pour but de séparer les différents éléments du programme.

== Règles et états

`internal/game/state.go` contient le plateau, les scores, les états de la partie
et les actions Try/Guess. `Round` garde les données courantes, tandis que
`CheckWin` vérifie les lignes, colonnes, diagonales et égalités.

Ce fichier ne connaît ni Ebitengine, ni WebSocket, ni l'interface. Ça permet
de tester les règles directement avec les tests de `tests/game`.

== Bot, protocole et réseau

`internal/bot` choisit les coups de l'ordinateur. Le bot reçoit le plateau et
les symboles, puis renvoie une case. Il ne décide pas quand appeler les règles
du jeu.

`internal/protocol` transforme une action en un octet, puis vérifie cet octet
à la réception. Le protocole reste indépendant du serveur et du navigateur.

`internal/network` donne une API commune au client : `Dial`, `Send`,
`Messages`, `Errors` et `Close`. Les fichiers `client_js.go` et
`client_notjs.go` fournissent les deux versions de cette API.

== Interface et client

`internal/ui` contient les assets, les boutons, le rendu du plateau et les
textes.

Le fichier `cmd/client/main.go` fait le lien entre Ebitengine, `Round`, le bot,
le réseau et l'interface. `Update` lit les clics et les touches, puis appelle
les bonnes fonctions. `Draw` demande à `internal/ui` d'afficher l'état courant.

Les fichiers `online_role_js.go` et `online_role_notjs.go` gèrent les
différences propres au navigateur et à la version native : rôle, room, lien
invité, adresse serveur et presse-papiers.

== Serveur, tests et déploiement

`cmd/server` est un serveur Go local. Il sert les fichiers du dossier `web`
et relaie les messages WebSocket entre host et guest.

`worker/index.js` fait le même rôle de relais sur Cloudflare, avec une room
par partie. `web` contient le client WebAssembly et les fichiers nécessaires
au navigateur. `wrangler.jsonc` lie le Worker, les assets et les Durable Objects.

Enfin, `tests` vérifie les règles et le protocole, tandis que les tests
`cmd/server/main_test.go` vérifient le relais local.

#notice-ia(titre: "Utilisation de l'IA")[
  L'IA a aidé à structurer le code en donnant les étapes de quelle partie isolé du fichier `main.go` de départ. Chaque "migration" de code vers son fichier finale à été faite par étape avec l'ia avec des tests et des vérifications humains intermédiares
]

= Images vectorielles avec fogleman/gg

On utilise `fogleman/gg` pour dessiner au démarrage la grille, le rond et la
croix dans des contextes 2D. Les images sont ensuite converties en
`ebiten.Image` et réutilisées pendant la partie.

Ceci évite de charger des fichiers SVG ou PNG pour chaque symbole. Les formes
restent nettes, les couleurs et les épaisseurs sont faciles à changer, et
Ebitengine garde le rendu final. De plus, la gesion d'objet vectoriels permet plus de dynamisme comme des changements de couleurs, par exemple nous avons deux couleurs différentes de grille pour indiquer si on peu jouer ou si c'est au tour de l'adversaire.

#notice-ia(titre: "Utilisation de l'IA")[
  Aide à la structure et à la syntaxe du code selon le fonctionnement de la librairie `gg`.
]


= Protocole de message
Voici le protocole de message imaginé pour les parties en ligne :
```go
//	|  X  |  Y  |T/G| R |RESERVED|
//	| 7-6 | 5-4 | 3 | 2 | 1 | 0  |
//
// X and Y contain the 1-based coordinates encoded on two bits.
// T/G is 0 for Try and 1 for Guess.
// R is 0 for placed and 1 for failed.
```
Toute l'info utile est contenue dans ce byte.

Les fonctions `EncodeTry`, `EncodeGuess`, `EncodeGuessResult` et
`DecodeMessage` encodent, décodent et valident ce format. Les coordonnées
sont 1 à 3 dans le protocole, alors que le plateau Go utilise 0 à 2.
`0xff` est un message spécial envoyé quand les deux joueurs sont connectés ;
il ne passe pas par le protocole normal.

#notice-ia(titre: "Utilisation de l'IA")[
  L'IA a aidé à appliquer les masques binaires, à prévoir les cas limites
  et à relire les tests de validation du protocole.
]

= Hosting sur Cloudflare et builds navigateur/native

Tout le jeu est hébergé sur Cloudflare car GitHub Pages était trop limité
pour le mode en ligne. Cloudflare sert les fichiers WebAssembly du dossier
`web` et reçoit les WebSockets sur `/ws`.

Le Worker vérifie la room et le rôle, puis choisit le Durable Object
correspondant avec `idFromName(room)`. Chaque code de partie crée ainsi une
instance séparée. Le Durable Object garde les rôles `host` et `guest`, envoie
`0xff` quand les deux sont connectés, puis relaie les octets binaires.

Dans `wrangler.jsonc`, `ROOMS` lie la classe `Room`, `ASSETS` sert les fichiers
du dossier `web`, et `run_worker_first` fait passer `/ws` par le Worker.
La migration `new_sqlite_classes` déclare le Durable Object.

Les build tags `js` et `!js` choisissent automatiquement la bonne
implémentation réseau. `client_js.go` utilise `syscall/js` et `WebSocket`
dans le navigateur, tandis que `client_notjs.go` utilise `gorilla/websocket`
en native. Les deux gardent la même API : `Dial`, `Conn`, `Messages`,
`Errors`, `Send` et `Close`. Dans le navigateur, l'adresse peut venir des
paramètres `server` et `room`; en native, `ONLINE_HOST` donne l'adresse.

#notice-ia(titre: "Utilisation de l'IA")[
  L'IA a aidé à suivre la configuration Wrangler/Cloudflare, à diagnostiquer
  les erreurs de route `/ws`, à expliquer les rooms et à vérifier les build
  tags `js` et `!js`.
]

= Algorithme pour le bot

= Effets sonores

= Conclusion

Au final, Ship-Tac-Toe est un petit jeu complet qui fonctionne hors ligne
contre le bot et en ligne avec deux joueurs. Le navigateur utilise le même
client Go compilé en WebAssembly, tandis que la version native garde la même
logique avec une autre couche réseau.

Le projet montre aussi qu'un jeu compact peut couvrir plusieurs domaines :
les règles, l'interface, les assets, le bot, les WebSockets, le déploiement
et les tests. Les choix restent pragmatiques : garder une structure lisible,
utiliser le minimum d'informations sur le réseau et pouvoir tester localement
avant de déployer sur Cloudflare.


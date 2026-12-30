# Essai 0.1 : fenêtre CalimeHV (essai)

Petit programme de test, écrit avec Go et Wails v2. Il ouvre une fenêtre et affiche :
le système, l'architecture, la version de WebView (non lue), le chemin du programme,
et les réglages lus à la fin du fichier lui-même.

**Rien de ce dossier n'a été compilé ni lancé.** Les fichiers ont été écrits seulement.

## Fichiers

- `main.go` : lance la fenêtre ; gère `--lire-bloc <fichier de sortie>` (sans fenêtre).
- `app.go` : informations affichées, lecture du bloc de réglages.
- `internal/bloc/` : ajout et lecture du bloc de réglages, avec tests.
- `cmd/ajoute-bloc/` : ajoute un bloc de réglages à un programme déjà construit.
- `frontend/dist/index.html` : la page (HTML et JavaScript simples, sans npm).
- `build.sh` : tests et construction Windows dans un conteneur Linux (non lancé).
- `mac-build.yml.exemple` : exemple de workflow GitHub pour Mac (non lancé, pas dans `.github`).

## Format du bloc de réglages

Ajouté à la fin du programme, dans cet ordre :

1. le JSON (au plus 64 Kio) ;
2. la longueur du JSON, en 8 octets, format little-endian ;
3. la marque `CHVCONF1` (8 octets).

## Construire sous Windows

Il faut Go et le CLI Wails v2 (non installés ici : rien n'a été installé sur le PC).

```
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.7
wails doctor
wails build
```

Le programme part dans `build\bin\`. Pour ajouter un bloc de test :

```
go run ./cmd/ajoute-bloc -entree build\bin\calimehv-essai.exe -reglages reglages.json
```

Test automatique sans fenêtre :

```
build\bin\calimehv-essai.exe --lire-bloc lecture.txt
```

## Construire sur Mac

```
wails build -platform darwin/universal
```

Non essayé. Il faut Xcode (ou ses outils en ligne de commande) et il faut sans doute
signer ou autoriser l'app au premier lancement. Le workflow `mac-build.yml.exemple`
fait la même chose sur un runner macOS de GitHub.

## Tests

```
go test ./internal/... ./cmd/...
```

Les tests utilisent des fichiers temporaires. Le paquet principal n'a pas de test.

## Essayé le 30/12 (Windows 10)

- Compilation et tests du bloc dans un conteneur Docker `golang:1.25` (chaîne Go 1.26 prise automatiquement) :
  `docker run --rm -e GOTOOLCHAIN=auto -v <ce dossier>:/src -w /src golang:1.25 sh build.sh`
- Fenêtre ouverte sur ce PC (WebView2 présent).
- Bloc ajouté par la commande Go et par Python, relu par le programme.

## Ce qui n'est pas testé

- PC sans WebView2, PC vierge d'un membre, alerte SmartScreen d'un fichier téléchargé, antivirus.
- Mac : ni compilation, ni fenêtre, ni bloc de réglages (la signature peut en être cassée).
- La ligne de commande `wails` et `wails.json`.

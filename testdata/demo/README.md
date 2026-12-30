# Démonstration du programme CalimeHV

Tout ici est inventé : personnages, dossier du jeu, jeton. Rien ne vient du serveur réel.

Le programme ne lit que son bloc de réglages (à la fin de l'`.exe`) et ce qui est dans le dossier de
configuration ; le dossier du jeu est donné par `preferences.json` (voir plus bas).

## 1. Lancer le faux serveur

Il faut Python 3 (bibliothèque standard seulement). Dans ce dossier :

```
python serveur_demo.py --acces jeton-demo-0123456789 --port 8765
```

Le serveur écrit ce qu'il reçoit dans `recu/` (à côté de lui) et n'affiche jamais le jeton.

## 2. Fabriquer le programme de démonstration

Le programme est fabriqué dans un conteneur Go (pas de Go sur le PC). Depuis la racine du dépôt
`calimehv-raccourci`, dans Git Bash :

```
MSYS_NO_PATHCONV=1 docker run --rm --cpus 3 -e GOTOOLCHAIN=auto -v "$(pwd -W):/src" -w /src golang:1.25 sh -c './build.sh'
```

Cela crée `build/CalimeHV.exe` (sans bloc de réglages).

## 3. Ajouter le bloc de réglages de la démo

Écris les réglages de démonstration dans `testdata/demo/reglages.json` :

```
{"format":1,"serveur":"http://localhost:8765","acces":"jeton-demo-0123456789","boites":{"stock":true,"ventes":true,"or":true,"metiers":true,"scans":true}}
```

Puis, depuis la racine du dépôt (même conteneur) :

```
MSYS_NO_PATHCONV=1 docker run --rm --cpus 3 -e GOTOOLCHAIN=auto -v "$(pwd -W):/src" -w /src golang:1.25 sh -c 'go run ./cmd/ajoute-bloc build/CalimeHV.exe build/CalimeHV-demo.exe testdata/demo/reglages.json'
```

Le fichier `build/CalimeHV-demo.exe` est le programme avec ses réglages.

## 4. Dire au programme où est le dossier du jeu de démonstration

Le programme range ses réglages copiés et ses préférences dans un dossier de configuration. Pour la démo, ce
dossier est remplacé par la variable `CALIMEHV_CONFIG_DIR` (réservée aux tests). Crée-y un fichier
`preferences.json` qui donne le chemin **complet** du dossier `testdata/demo/jeu` de ce PC :

```
{"langue":"fr","dossier_jeu":"C:\\chemin\\complet\\vers\\calimehv-raccourci\\testdata\\demo\\jeu"}
```

Dans Git Bash, depuis la racine du dépôt :

```
mkdir -p build/config-demo
# écris le JSON ci-dessus dans build/config-demo/preferences.json (remplace le chemin)
export CALIMEHV_CONFIG_DIR="$(pwd -W)/build/config-demo"
```

## 5. Lancer et voir

Lance `build/CalimeHV-demo.exe` dans la même fenêtre Git Bash (variable `CALIMEHV_CONFIG_DIR` définie). Au
lancement, le programme lit les réglages, le dossier du jeu et le compte, et montre ce qui serait envoyé. Rien
n'est écrit dans le jeu et rien n'est envoyé à ce moment-là.

Clique sur « Envoyer ». Le serveur de démonstration écrit `testdata/demo/recu/addon.lua` (et `auctionator.lua`
si la case « scans » est cochée). Le programme écrit `Choix.lua` dans `testdata/demo/jeu/Interface/AddOns/CalimeHV/`.

Personnages à voir : `Exemple Un` (dans le compte, case cochée) et `Exemple Deux` (hors compte, case désactivée).

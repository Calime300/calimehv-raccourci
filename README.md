# calimehv-raccourci

Programme lancé sur le PC d'un membre (Windows et Mac) : il envoie au serveur les seules données choisies par le
membre, et installe ou met à jour l'addon CalimeHV.

## Le programme

Il se télécharge depuis son compte sur le site, déjà réglé (adresse et accès sont à la fin du fichier). Au lancement il
lit et montre, sans rien écrire ni envoyer.

- **Cases et personnages** : les mêmes que sur le site, enregistrés au clic. Seuls les personnages déjà connectés avec
  l'addon apparaissent.
- **Envoyer** : envoie les seules données choisies et écrit `Choix.lua` dans le dossier de l'addon. Taper ensuite
  `/reload` en jeu.
- **Mises à jour** : le programme et l'addon, après un clic. Auctionator s'installe à part (le programme montre un lien).
- Windows peut avertir que le programme n'est pas signé : « Informations complémentaires », puis « Exécuter quand même ».

## Fabriquer

Dans un conteneur Go (rien à installer sur le PC), depuis la racine du dépôt :

```
docker run --rm --cpus 3 -e GOTOOLCHAIN=auto -v "${PWD}:/src" -w /src golang:1.25 sh -c "sh build.sh 1.0.0"
```

Le résultat est `build/CalimeHV.exe`. L'icône vient de `winres/` (`rsrc_windows_amd64.syso`). Sur un Mac :
`./build-mac.sh 1.0.0` (jamais essayé). `testdata/demo/README.md` explique comment essayer avec des données inventées.

## envoyer.py (ancienne version de test)

Gardé en attendant la fin des essais du programme. Il envoie `CalimeHV.lua` et `Auctionator.lua` entiers ; le serveur
n'en garde que les parties cochées.

- Il demande **Python 3** (aucune autre bibliothèque à installer).
- Les données envoyées partent vers le **serveur que vous indiquez**.
- Le dossier du jeu est **lu seulement**.

### Utilisation

Première fois, indiquez le dossier du jeu (celui qui contient `WTF`) et le serveur :

```
python envoyer.py --jeu "C:\Chemin\vers\World of Warcraft\_forever_" --serveur http://localhost:8766
```

Enregistrez le jeton. Il est lu sur l'entrée standard (il n'est jamais affiché) et sauvegardé dans `jeton.txt` :

```
... | python envoyer.py --enregistrer-jeton
```

Ensuite, un simple envoi suffit :

```
python envoyer.py
```

Sous Windows, un double-clic sur `envoyer.cmd` fait la même chose : un seul envoi, puis la fenêtre attend
une touche avant de se fermer.

Options :

- `--compte NOM` : choisir le compte si le jeu en a plusieurs (sinon le fichier le plus récemment modifié est pris).
- `--force` : renvoyer les fichiers même si rien n'a changé.

Le dossier du jeu et le serveur sont mémorisés dans `config.json`. Un fichier n'est renvoyé que s'il a changé
depuis le dernier envoi réussi (`etat.json`). Le programme s'arrête avec un code 0 seulement si tout ce qui était
nécessaire a été envoyé.

Adresse du serveur : `http` n'est permis que pour `localhost`, `127.0.0.1`, `::1` ou une adresse IP du réseau
local. Partout ailleurs, il faut `https`. Les redirections sont refusées.

Fichiers locaux (ignorés par git) : `config.json`, `jeton.txt`, `etat.json`.

### Tests

Depuis la racine du dépôt :

```
python -m unittest
```

Les tests utilisent des dossiers temporaires et un faux serveur local. Ils ne touchent ni au vrai jeu ni au vrai serveur.

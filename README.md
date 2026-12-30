# calimehv-raccourci

Programme lancé sur le PC d'un membre (Windows et Mac) : il envoie au serveur les seules données choisies par le
membre, et installe ou met à jour l'addon CalimeHV.

## envoyer.py (version de test)

Petit programme de test (proof of concept) qui envoie au serveur CalimeHV deux fichiers de sauvegarde du jeu :
`CalimeHV.lua` et `Auctionator.lua`.

- Il demande **Python 3** (aucune autre bibliothèque à installer).
- Les données envoyées partent vers le **serveur que vous indiquez**. Pour un test, c'est un serveur local.
- Le dossier du jeu est **lu seulement** : le programme n'y écrit, renomme ou crée rien.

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

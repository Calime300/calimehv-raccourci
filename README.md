# calimehv-raccourci

Programme lancé sur le PC d'un membre (Windows et Mac) : il envoie au serveur les seules données choisies par le
membre, et installe ou met à jour l'addon CalimeHV.

## Le programme

Il se télécharge depuis son compte sur le site, dans un zip (`CalimeHV-programme.zip`) à dézipper en entier avant de le
lancer. Le zip contient deux fichiers : le programme, identique pour tous, et `CalimeHV-reglages.json` (adresse, accès,
cases), à garder à côté du programme. Au lancement il lit ce fichier, puis garde sa copie dans le dossier de
configuration du PC. Il lit et montre, sans rien écrire ni envoyer.

Sans réglages (zip non dézippé, fichier manquant), il dit « Dézippe tout le dossier puis relance CalimeHV. » et n'envoie
rien. Un programme d'avant ce changement, qui porte ses réglages à la fin, marche toujours.

- **Cases et personnages** : les mêmes que sur le site, enregistrés au clic. Seuls les personnages déjà connectés avec
  l'addon apparaissent.
- **Retéléchargé** : un fichier de réglages à côté du programme qui porte une autre adresse ou un autre accès que la
  copie gardée sur le PC la remplace, et tout est renvoyé au prochain envoi. Ne relance pas un ancien exe : il
  reprendrait la main.
- **Mise à jour du programme** : le nouveau programme est le fichier publié, identique octet pour octet. Il n'ajoute
  rien à la fin. Avant de remplacer l'ancien, il vérifie que la copie des réglages est bien écrite ; sinon il ne
  remplace rien et le dit.
- **Envoyer** : envoie les données du jeu. L'addon recueille tout ; le programme et le site choisissent ce qui part.
  Envoyer n'écrit rien dans le jeu.
- **Envoyer automatiquement** (case en haut de la fenêtre, cochée par défaut) : tant que le programme est ouvert, un
  `/reload` ou une déconnexion en jeu, qui réécrit les fichiers du jeu, envoie les données tout seul. Le programme
  ne fait que lire la date et la taille des fichiers (toutes les 2 secondes) et n'écrit rien dans le jeu. Le lancer
  n'envoie rien ; un changement déjà présent au lancement n'est pas envoyé. Un envoi raté n'est pas refait en boucle :
  le prochain `/reload` ou « Envoyer » recommence. Case décochée : rien ne part sans « Envoyer ». Le choix reste sur ce PC.
- **Lancer au démarrage de l'ordinateur** (case au-dessus d'« Envoyer automatiquement », décochée par défaut, Windows) :
  CalimeHV s'ouvre quand la session Windows s'allume. Le choix est dans le registre de ce PC, et rien n'est envoyé au lancement.
- **Mises à jour** : le programme et l'addon, après un clic. Après une installation ou une mise à jour de l'addon,
  taper `/reload` en jeu. Auctionator s'installe à part (le programme montre un lien).
- Windows peut avertir que le programme n'est pas signé : « Informations complémentaires », puis « Exécuter quand même ».

Le bouton « Mettre à jour les recettes de guilde » écrit `Guilde.lua` dans le dossier de l'addon CalimeHV (aussi
après une installation de l'addon). Tapez `/reload` en jeu pour les voir.

## Fabriquer

Dans un conteneur Go (rien à installer sur le PC), depuis la racine du dépôt :

```
docker run --rm --cpus 3 -e GOTOOLCHAIN=auto -v "${PWD}:/src" -w /src golang:1.25 sh -c "sh build.sh 1.0.0"
```

Le résultat est `build/CalimeHV.exe`. L'icône vient de `winres/` (`rsrc_windows_amd64.syso`). Sur un Mac :
`./build-mac.sh 1.0.0` (jamais essayé). `testdata/demo/README.md` explique comment essayer avec des données inventées.

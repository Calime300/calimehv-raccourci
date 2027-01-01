# calimehv-raccourci

Programme lancé sur le PC d'un membre (Windows et Mac) : il envoie au serveur les seules données choisies par le
membre, et installe ou met à jour l'addon CalimeHV.

## Le programme

Il se télécharge depuis son compte sur le site, dans un zip (`CalimeHV-programme.zip`) à dézipper avant de le lancer. Il est déjà réglé (adresse et accès sont à la fin du fichier). Au lancement il
lit et montre, sans rien écrire ni envoyer.

- **Cases et personnages** : les mêmes que sur le site, enregistrés au clic. Seuls les personnages déjà connectés avec
  l'addon apparaissent.
- **Retéléchargé** : un programme qui porte un autre accès que les réglages gardés sur le PC les remplace, et tout
  est renvoyé au prochain envoi. Ne relance pas un ancien exe : il reprendrait la main.
- **Envoyer** : envoie les données du jeu. L'addon recueille tout ; le programme et le site choisissent ce qui part.
  Envoyer n'écrit rien dans le jeu.
- **Envoyer automatiquement** (case en haut de la fenêtre, cochée par défaut) : tant que le programme est ouvert, un
  `/reload` ou une déconnexion en jeu, qui réécrit les fichiers du jeu, envoie les données tout seul. Le programme
  ne fait que lire la date et la taille des fichiers (toutes les 2 secondes) et n'écrit rien dans le jeu. Le lancer
  n'envoie rien ; un changement déjà présent au lancement n'est pas envoyé. Un envoi raté n'est pas refait en boucle :
  le prochain `/reload` ou « Envoyer » recommence. Case décochée : rien ne part sans « Envoyer ». Le choix reste sur ce PC.
- **Ouvrir et fermer avec WoW** (case au-dessus d'« Envoyer automatiquement », décochée par défaut, Windows) :
  CalimeHV s'ouvre quand tu lances WoW et se ferme quand tu le quittes. Une petite veille, sans fenêtre, démarre avec
  Windows. Elle regarde la liste des programmes en cours toutes les 5 secondes : elle ne lit ni la mémoire du jeu,
  ni ses fichiers. Elle ouvre la fenêtre quand `Wow.exe` passe de fermé à ouvert (pas de seconde fenêtre si une est
  déjà ouverte ; au premier tour, rien). Le programme ne se ferme qu'une fois la case cochée, si la fenêtre a vu WoW
  ouvert, si WoW est fermé depuis 10 secondes, et si rien n'est en cours d'envoi ou de mise à jour. Un envoi raté
  garde la fenêtre ouverte pour que tu voies l'erreur. Fermer la fenêtre pendant le jeu ne la rouvre pas avant le
  prochain lancement de WoW. Le dossier du jeu mémorisé sert à reconnaître WoW ; sans lui, le nom du programme suffit.
  Le choix est dans le registre de ce PC (valeur « CalimeHV » = le programme avec `--veille`). Cocher la case
  démarre la veille tout de suite ; la décocher l'arrête. Rien n'est envoyé par ce réglage.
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

# calimehv-raccourci

Programme lancé sur le PC d'un membre (Windows et Mac) : il envoie au serveur les seules données choisies par le
membre, et installe ou met à jour l'addon CalimeHV.

- Réponds en français, avec des mots simples. Code commenté en anglais, interface en français et en anglais.
- Ne committe que si on te le demande.
- Ce dépôt sera public : aucune adresse de serveur, clé ou donnée personnelle (exemples inventés seulement).
- Les données du jeu partent au clic sur « Envoyer », ou seules quand, programme ouvert, le jeu réécrit ses fichiers
  (`/reload`, déconnexion). Le lancement n'envoie rien. Une case ou un personnage cliqué est un réglage : il est
  enregistré tout de suite, comme sur le site.
- Rien n'est écrit dans le jeu avant un clic (installer l'addon).
- Le dossier du jeu n'est écrit que dans celui de l'addon CalimeHV, à l'installation ou à la mise à jour, après un clic.
- L'identité du membre est son compte Battle.net, porté par l'accès du programme : ne compare pas les noms de
  personnages avec Battle.net (il ne donne que le prénom).
- Les textes des cases et des personnages sont les mêmes que ceux du site (`calimehv-serveur/web/src/lib/reception.ts`) :
  change les deux ensemble, un test de chaque côté le vérifie. Le style suit celui du site.
- Pas de Go sur le PC : compile et teste dans un conteneur `golang` (`build.sh <version>`). Sur un Mac :
  `build-mac.sh <version>`. La version donnée à la compilation doit être celle publiée sur le serveur.

Les specs sont dans `../calimehv-specs/openspec/specs/` (`upload-launcher`, `upload-choices`) ; le Mac dans
`../calimehv-specs/openspec/changes/raccourci-mac/`.

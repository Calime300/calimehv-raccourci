# Essai 0.5 : le fichier de choix

But : savoir si un fichier de choix écrit par un programme externe est relu après `/reload`,
et si les données sauvegardées par l'addon peuvent être relues.

Ce test est jetable. Il ne touche à rien d'autre dans le jeu.

## Étapes à faire à la main

Le dossier de l'addon est `Interface\AddOns\CalimeHVChoix`.

1. Copie le dossier `CalimeHVChoix` dans `Interface\AddOns`. Lance le jeu. Note ce qui s'écrit dans le chat.
2. SANS quitter le jeu, copie les deux fichiers du dossier `etape2` (`Choices.lua` et `Late.lua`)
   dans `Interface\AddOns\CalimeHVChoix`, en remplaçant `Choices.lua`. Tape `/reload`. Note ce qui s'écrit.
3. Si `Late.lua` est toujours absent (le chat dit « Late.lua absent »), quitte le jeu, relance-le.
   Note ce qui s'écrit.
4. Tape `/reload` une fois de plus, pour que les données soient sauvegardées. Puis envoie le tableau rempli.
5. Supprime le dossier `CalimeHVChoix` de `Interface\AddOns` quand c'est fini.

Commande utile à tout moment : `/calchoix` (affiche les valeurs, sans compter un chargement).

## Tableau à remplir

| Étape | Ce qui s'écrit dans le chat | « version » lue | « Late » lu ou « Late.lua absent » |
|---|---|---|---|
| 1. Premier lancement | | | |
| 2. Après `/reload` (sans quitter) | | | |
| 3. Après redémarrage (si besoin) | | | |
| 4. Dernier `/reload` | | | |

Le nombre de « chargements » augmente à chaque connexion et à chaque `/reload`.

// Package i18n translates the messages of the program. The French text is the source: the internal packages
// write French, and the English is looked up here. A message with no English entry is shown in French.
//
// A table entry is a French text and its English text. A "{}" in the French text stands for any part of the
// message (a name, a number). The English text keeps the same "{}" in the same order.
package i18n

import (
	"regexp"
	"strings"
)

// Langues are the languages the program knows. "fr" is the source language.
const (
	FR = "fr"
	EN = "en"
)

type entree struct {
	fr, en string
}

type modele struct {
	re *regexp.Regexp
	en string
}

var (
	exacts    = map[string]string{}
	modeles   []modele
	tableFR   = []entree{}
	tableMsgs = []entree{
		// Boxes and characters, saved at each click (internal/appli)
		{"Enregistré sur le serveur.", "Saved on the server."},
		{"Lis d'abord les réglages : clique sur « Réessayer » ou relance le programme.", "Read the settings first: click « Try again » or restart the program."},
		{"Case inconnue.", "Unknown box."},
		{"Personnage inconnu : clique sur « Réessayer ».", "Unknown character: click « Try again »."},
		{"Non enregistré sur le serveur ({}) : {} Ce choix est remis comme sur le serveur.", "Not saved on the server ({}): {} This choice is put back as on the server."},

		// Settings block (internal/bloc)
		{"aucun bloc de réglages", "no settings block"},
		{"bloc de réglages trop grand (plus de 64 Kio)", "settings block too large (more than 64 KiB)"},
		{"bloc de réglages tronqué", "settings block cut off"},
		{"bloc de réglages abîmé (longueur ou JSON invalide)", "settings block damaged (length or JSON invalid)"},
		{"réglages : le JSON n'est pas valide", "settings: the JSON is not valid"},

		// Program settings (internal/reglages)
		{"Dossier de configuration de l'utilisateur introuvable.", "User configuration folder not found."},
		{"Réglages : le JSON n'est pas valide.", "Settings: the JSON is not valid."},
		{"Réglages : format inconnu (seul le format 1 existe).", "Settings: unknown format (only format 1 exists)."},
		{"Réglages : accès absent.", "Settings: access missing."},
		{"Le fichier de réglages est illisible.", "The settings file cannot be read."},
		{"Dézippe tout le dossier puis relance CalimeHV.", "Unzip the whole folder, then restart CalimeHV."},
		{"Le fichier CalimeHV-reglages.json à côté du programme est abîmé. Dézippe tout le dossier puis relance CalimeHV.",
			"The file CalimeHV-reglages.json next to the program is damaged. Unzip the whole folder, then restart CalimeHV."},
		{"La copie des réglages n'est pas écrite. Rien n'a été remplacé.",
			"The settings copy is not written. Nothing was replaced."},
		{"Réglages du programme illisibles : {}", "Program settings cannot be read: {}"},
		{"Impossible de créer le dossier de configuration.", "Cannot create the configuration folder."},
		{"Impossible d'écrire la copie des réglages.", "Cannot write the copy of the settings."},

		// Server client (internal/serveur)
		{"Adresse du serveur invalide.", "Server address invalid."},
		{"Adresse du serveur invalide. Exemple : https://serveur.exemple.fr",
			"Server address invalid. Example: https://serveur.exemple.fr"},
		{"Adresse du serveur invalide : pas de ?, de # ni de mot de passe dans l'adresse.",
			"Server address invalid: no ?, # or password in the address."},
		{"Adresse en http refusée : seuls localhost et le réseau local sont permis. Utilise https.",
			"Address in http refused: only localhost and the local network are allowed. Use https."},
		{"Accès absent dans les réglages du programme.", "Access missing in the program settings."},
		{"Serveur injoignable ou délai dépassé. Vérifie l'adresse et que le serveur tourne.",
			"Server unreachable or timed out. Check the address and that the server is running."},
		{"Connexion coupée pendant la réponse du serveur.", "Connection cut during the server's answer."},
		{"Le serveur répond par une redirection ({}). Envoi arrêté, l'accès n'a pas été renvoyé.",
			"The server answers with a redirect ({}). Send stopped, the access was not sent again."},
		{"Accès refusé par le serveur (401). Demande au responsable un nouveau programme.",
			"Access refused by the server (401). Ask the manager for a new program."},
		{"Accès refusé par le serveur (403).", "Access refused by the server (403)."},
		{"Fichier trop gros pour le serveur (413).", "File too large for the server (413)."},
		{"Contenu refusé par le serveur (422).", "Content refused by the server (422)."},
		{"Erreur {} du serveur.", "Server error {}."},
		{"Réponse inattendue du serveur (réglages).", "Unexpected answer from the server (settings)."},
		{"Choix impossibles à préparer pour l'envoi.", "Choices cannot be prepared for sending."},
		{"Cases impossibles à préparer pour l'envoi.", "Boxes cannot be prepared for sending."},
		{"Genre de fichier inconnu.", "Unknown file kind."},
		{"Fichier trop gros une fois lu : 40 Mo au plus. Rien n'a été envoyé.",
			"File too large once read: 40 MB at most. Nothing was sent."},
		{"Compression impossible.", "Compression impossible."},
		{"Fichier trop gros (plus de 8 Mo compressé). Rien n'a été envoyé.",
			"File too large (more than 8 MB compressed). Nothing was sent."},
		{"Réponse inattendue du serveur.", "Unexpected answer from the server."},

		// Game files (internal/fichier)
		{"{} : fichier introuvable ou illisible.", "{}: file not found or unreadable."},
		{"{} : fichier trop gros.", "{}: file too large."},
		{"{} : lecture impossible.", "{}: cannot be read."},
		{"{} : le fichier a changé pendant la lecture (le jeu écrit peut-être dedans). Réessaie dans un instant.",
			"{}: the file changed while it was read (the game may be writing to it). Try again in a moment."},

		// Game folder and account (internal/jeu)
		{"Dossier _forever_ du jeu introuvable. Lance le jeu une fois, ou choisis le dossier à la main.", "The game's _forever_ folder was not found. Start the game once, or choose the folder yourself."},
		{"Dossier WTF\\Account introuvable dans le dossier du jeu.", "WTF\\Account folder not found in the game folder."},
		{"Aucun dossier de compte dans WTF\\Account.", "No account folder in WTF\\Account."},
		{"Plusieurs dossiers de compte : choisis le tien dans la liste.",
			"Several account folders: pick yours in the list."},
		{"Choisis un dossier de la liste.", "Choose a folder from the list."},
		{"Impossible de mémoriser le compte choisi.", "Cannot remember the chosen account."},
		{"Impossible de mémoriser le réglage de l'envoi automatique.",
			"Cannot remember the automatic send setting."},

		// Start with the computer (internal/appli/demarrage.go)
		{"Le lancement au démarrage n'est pas disponible sur ce système.",
			"Starting with the computer is not available on this system."},
		{"Impossible de changer le lancement au démarrage de l'ordinateur.",
			"Cannot change starting with the computer."},

		// The send (internal/envoi)
		{"Réglages reçus du serveur.", "Settings received from the server."},
		{"Compte utilisé : {}", "Account used: {}"},
		{"CalimeHV.lua illisible : {}", "CalimeHV.lua cannot be read: {}"},
		{"CalimeHV.lua : données CalimeHVDB absentes.", "CalimeHV.lua: CalimeHVDB data missing."},
		{"CalimeHV.lua : format inconnu (seul le format 1 est accepté).",
			"CalimeHV.lua: unknown format (only format 1 is accepted)."},
		{"Cases envoyées au serveur.", "Boxes sent to the server."},
		{"Cases : déjà à jour, rien envoyé.", "Boxes: already up to date, nothing sent."},
		{"Cases non envoyées : rien d'autre n'a été envoyé. {}", "Boxes not sent: nothing else was sent. {}"},
		{"Choix envoyés au serveur : {}.", "Choices sent to the server: {}."},
		{"Choix : {} à envoyer au serveur à chaque envoi.", "Choices: {} to send to the server at each send."},
		{"Choix : rien de nouveau pour le serveur.", "Choices: nothing new for the server."},
		{"CalimeHV : aucun personnage coché, rien envoyé.", "CalimeHV: no character checked, nothing sent."},
		{"CalimeHV : aucun personnage coché, rien ne sera envoyé.",
			"CalimeHV: no character checked, nothing will be sent."},
		{"CalimeHV : impossible à préparer. {}", "CalimeHV: cannot be prepared. {}"},
		{"Auctionator : case « scans » non cochée, rien envoyé.", "Auctionator: « scans » box not checked, nothing sent."},
		{"Auctionator : case « scans » non cochée, rien ne sera envoyé.",
			"Auctionator: « scans » box not checked, nothing will be sent."},
		{"Un envoi a échoué. {}", "A send failed. {}"},
		{"État des envois impossible à écrire.", "The record of sends cannot be written."},
		{"État des envois illisible. Supprime-le puis relance.", "The record of sends cannot be read. Delete it, then restart."},
		{"{} : rien de nouveau depuis le dernier envoi, rien envoyé.", "{}: nothing new since the last send, nothing sent."},
		{"{} : échec. {} L'ancien état est gardé.", "{}: failed. {} The previous record is kept."},
		{"{} : envoyé, le serveur a mis ses données à jour.", "{}: sent, the server updated its data."},
		{"{} : envoyé, le serveur avait déjà ces données.", "{}: sent, the server already had this data."},
		{"{} : sera envoyé.", "{}: will be sent."},
		{"{} : déjà à jour, rien ne sera envoyé.", "{}: already up to date, nothing will be sent."},
		{"Auctionator.lua : {}", "Auctionator.lua: {}"},

		// Saved data of the addon (internal/lua), technical messages
		{"fin du fichier inattendue", "unexpected end of file"},
		{"{} (position {})", "{} (position {})"},
		{"clé de table non prise en charge", "table key not supported"},
		{"nombre non prévu dans les données", "number not expected in the data"},
		{"valeur non prise en charge à écrire", "value not supported for writing"},
		{"chaîne longue non terminée", "long string not finished"},
		{"valeur non prise en charge", "value not supported"},
		{"valeur non prise en charge : {}", "value not supported: {}"},
		{"tables trop imbriquées", "tables nested too deeply"},
		{"« , » ou « } » attendu dans une table", "',' or '}' expected in a table"},
		{"chaîne non terminée", "string not finished"},
		{"chaîne non terminée (retour à la ligne)", "string not finished (line break)"},
		{"échappement inconnu", "unknown escape"},
		{"nombre hexadécimal incorrect", "hexadecimal number incorrect"},
		{"nombre trop grand", "number too large"},
		{"exposant incorrect", "exponent incorrect"},
		{"nombre incorrect", "number incorrect"},
		{"instruction attendue", "statement expected"},

		// Window messages (internal/appli)
		{"Dossier du jeu choisi.", "Game folder chosen."},
		{"Choisis le dossier _forever_ de World of Warcraft.", "Choose the _forever_ folder of World of Warcraft."},
		{"Choisis le dossier _forever_ de World of Warcraft, pas celui d'une autre version du jeu.",
			"Choose the _forever_ folder of World of Warcraft, not another version of the game."},
		{"Aucun dossier choisi.", "No folder chosen."},
		{"Envoi déjà en cours.", "A send is already running."},
		{"Le dossier du jeu n'est pas encore connu.", "The game folder is not known yet."},
		{"Lecture impossible : {}", "Cannot read: {}"},
		{"Le programme n'a pas pu lire ses réglages : {}", "The program could not read its settings: {}"},
		{"Dossier de configuration : {}", "Configuration folder: {}"},
		{"Réglages du programme et dossier du jeu lus. Rien n'a été écrit ni envoyé.",
			"Program settings and game folder read. Nothing was written or sent."},
		{"Le programme ne sait pas trouver le dossier du jeu.", "The program cannot find the game folder."},
		{"Ce programme n'a pas pu lire le dossier du jeu. Choisis-le à la main.",
			"This program could not read the game folder. Choose it by hand."},
		{"L'envoi n'est pas complet. Regarde le détail de l'envoi, corrige le problème, puis clique sur « Envoyer » pour recommencer.",
			"The send is not complete. Check the send details, fix the problem, then click « Send » to try again."},
		{"Envoi terminé.", "Send finished."},
		{"Impossible de mémoriser le dossier du jeu.", "Cannot remember the game folder."},
		{"Rapport d'envoi CalimeHV", "CalimeHV send report"},

		// Updates of the program and the addon (internal/serveur, internal/miseajour, internal/appli)
		{"Réponse inattendue du serveur (versions).", "Unexpected answer from the server (versions)."},
		{"Fichier trop gros pour le programme : téléchargement arrêté.",
			"File too large for the program: download stopped."},
		{"Fichier reçu de taille différente de celle annoncée par le serveur. Rien n'a été remplacé.",
			"File received has a different size from the one the server announced. Nothing was replaced."},
		{"Fichier reçu différent de celui annoncé par le serveur (empreinte). Rien n'a été remplacé.",
			"File received differs from the one the server announced (fingerprint). Nothing was replaced."},
		{"Le nouveau programme ne peut pas être écrit à côté de l'ancien.",
			"The new program cannot be written next to the old one."},
		{"Le nouveau programme écrit ne correspond pas au fichier reçu. Rien n'a été remplacé.",
			"The new program written does not match the file received. Nothing was replaced."},
		{"Le programme actuel ne peut pas être mis de côté. Rien n'a été remplacé.",
			"The current program cannot be set aside. Nothing was replaced."},
		{"L'ancien programme n'a pas pu être remis en place. Renomme le fichier « {} » en « {} ».",
			"The old program could not be put back. Rename the file « {} » to « {} »."},
		{"Le nouveau programme n'a pas pu être mis en place. L'ancien est gardé.",
			"The new program could not be put in place. The old one is kept."},
		{"Addon : fichier zip illisible. Rien n'a été installé.", "Addon: zip file unreadable. Nothing was installed."},
		{"Addon : chemin refusé dans le zip. Rien n'a été installé.",
			"Addon: path refused in the zip. Nothing was installed."},
		{"Addon : lien ou fichier spécial refusé dans le zip. Rien n'a été installé.",
			"Addon: link or special file refused in the zip. Nothing was installed."},
		{"Addon : seul le dossier CalimeHV est permis dans le zip. Rien n'a été installé.",
			"Addon: only the CalimeHV folder is allowed in the zip. Nothing was installed."},
		{"Addon : un fichier est en dehors du dossier CalimeHV. Rien n'a été installé.",
			"Addon: a file is outside the CalimeHV folder. Nothing was installed."},
		{"Addon : trop de fichiers dans le zip. Rien n'a été installé.",
			"Addon: too many files in the zip. Nothing was installed."},
		{"Addon : un fichier est présent deux fois. Rien n'a été installé.",
			"Addon: a file is listed twice. Nothing was installed."},
		{"Addon : un fichier est trop gros. Rien n'a été installé.", "Addon: a file is too large. Nothing was installed."},
		{"Addon : trop gros une fois dézippé. Rien n'a été installé.",
			"Addon: too large once unzipped. Nothing was installed."},
		{"Addon : fichier du zip illisible. Rien n'a été installé.",
			"Addon: a file in the zip cannot be read. Nothing was installed."},
		{"Addon : le fichier CalimeHV.toc manque. Rien n'a été installé.",
			"Addon: the CalimeHV.toc file is missing. Nothing was installed."},
		{"Dossier Interface\\AddOns introuvable dans le dossier du jeu. Rien n'a été installé.",
			"Interface\\AddOns folder not found in the game folder. Nothing was installed."},
		{"Addon : chemin refusé. Rien n'a été installé.", "Addon: path refused. Nothing was installed."},
		{"Dossier de l'addon CalimeHV impossible à créer.", "CalimeHV addon folder cannot be created."},
		{"Dossier de l'addon impossible à créer. L'ancienne version est gardée.",
			"Addon folder cannot be created. The old version is kept."},
		{"Fichier de l'addon impossible à écrire. L'ancienne version est gardée.",
			"Addon file cannot be written. The old version is kept."},
		{"Fichier de l'addon impossible à remplacer. L'ancienne version est gardée.",
			"Addon file cannot be replaced. The old version is kept."},
		{"version de l'addon : {}", "addon version: {}"},
		{"Une mise à jour est déjà en cours.", "An update is already running."},
		{"Aucune nouvelle version du programme à installer.", "No newer program version to install."},
		{"Programme mis à jour. Ferme-le puis relance-le pour utiliser la nouvelle version.",
			"Program updated. Close it, then start it again to use the new version."},
		{"Attends la fin de l'envoi avant d'installer l'addon.", "Wait for the send to finish before installing the addon."},
		{"Aucun addon publié pour l'instant.", "No addon published yet."},
		{"L'addon CalimeHV est déjà à jour.", "The CalimeHV addon is already up to date."},
		{"Addon CalimeHV installé ou mis à jour.", "CalimeHV addon installed or updated."},

		// Guild recipes (button in the addon area)
		{"Recettes mises à jour. Tape /reload dans le jeu.", "Recipes updated. Type /reload in the game."},
		{"Une mise à jour des recettes de guilde est déjà en cours.", "A guild recipes update is already running."},
		{"Attends la fin de la mise à jour des recettes de guilde.", "Wait for the guild recipes update to end."},
		{"Attends la fin de la mise à jour de l'addon.", "Wait for the addon update to end."},
		{"Attends la fin de l'envoi avant de mettre à jour les recettes de guilde.", "Wait for the send to end before updating the guild recipes."},
		{"Dossier Interface\\AddOns introuvable dans le dossier du jeu. Rien n'a été écrit.", "Interface\\AddOns folder not found in the game folder. Nothing was written."},
		{"L'addon CalimeHV n'est pas installé dans le jeu. Installe-le d'abord avec « Installer l'addon », puis refais ce clic.", "The CalimeHV addon is not installed in the game. Install it first with “Install the addon”, then click again."},
		{"Réponse inattendue du serveur (recettes de guilde).", "Unexpected answer from the server (guild recipes)."},
		{"Format des recettes de guilde inconnu : le programme doit être mis à jour.", "Unknown guild recipes format: the program must be updated."},
		{"Recettes de guilde refusées : un identifiant de métier n'est pas un nombre entier.", "Guild recipes refused: a profession id is not a whole number."},
		{"Recettes de guilde refusées : un identifiant de sort n'est pas un nombre entier.", "Guild recipes refused: a spell id is not a whole number."},
		{"Recettes de guilde refusées : un identifiant d'objet n'est pas un nombre entier.", "Guild recipes refused: an item id is not a whole number."},
		{"Recettes de guilde trop grosses (plus de 10 Mo). Rien n'a été écrit.", "Guild recipes too big (more than 10 MB). Nothing was written."},
		{"Guilde.lua existe mais n'est pas un fichier ordinaire. Rien n'a été écrit.", "Guilde.lua exists but is not a plain file. Nothing was written."},
		{"Fichier Guilde.lua impossible à écrire. L'ancienne version est gardée.", "Guilde.lua file cannot be written. The old version is kept."},

		// Step names and states (report)
		{"Réglages du serveur", "Server settings"},
		{"Dossier du jeu et compte", "Game folder and account"},
		{"Cases", "Boxes"},
		{"Choix des personnages", "Characters' choices"},
		{"CalimeHV", "CalimeHV"},
		{"Auctionator", "Auctionator"},
		{"attente", "waiting"},
		{"en_cours", "running"},
		{"fait", "done"},
		{"echec", "failed"},
	}
)

func init() {
	tableFR = append(tableFR, tableMsgs...)
	for _, e := range tableMsgs {
		if !strings.Contains(e.fr, "{}") {
			exacts[e.fr] = e.en
			continue
		}
		parts := strings.Split(e.fr, "{}")
		quoted := make([]string, len(parts))
		for i, p := range parts {
			quoted[i] = regexp.QuoteMeta(p)
		}
		re := regexp.MustCompile("^" + strings.Join(quoted, "(.*?)") + "$")
		modeles = append(modeles, modele{re: re, en: e.en})
	}
}

// Traduire returns the message in the language. The French text is returned as it is for "fr", and when no
// English entry is known for a message.
func Traduire(texte, langue string) string {
	if langue != EN {
		return texte
	}
	if en, ok := exacts[texte]; ok {
		return en
	}
	for _, m := range modeles {
		sous := m.re.FindStringSubmatch(texte)
		if sous == nil {
			continue
		}
		morceaux := strings.Split(m.en, "{}")
		var b strings.Builder
		for i, p := range morceaux {
			b.WriteString(p)
			if i < len(sous)-1 {
				b.WriteString(sous[i+1])
			}
		}
		return b.String()
	}
	return texte
}

// Langue returns FR or EN for a locale name such as "fr-FR" or "en_US". Any other language gives EN.
func Langue(nom string) string {
	nom = strings.ToLower(strings.TrimSpace(nom))
	if strings.HasPrefix(nom, "fr") {
		return FR
	}
	return EN
}

// Entrees returns the number of table entries (used by the tests).
func Entrees() int {
	return len(tableFR)
}

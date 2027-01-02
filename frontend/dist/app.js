// Window logic: draws the state sent by the Go side and sends the member's clicks back to it.
// Only textContent is used for text that comes from the server or the game files.

// The boxes and characters texts. They must match the site (web/src/lib/reception.ts) and the shared file
// web/tests/fixtures/reception-attendu.json: a Go test (internal/appli/sync_test.go) fails when they differ.
// RECEPTION-DEBUT
var RECEPTION = {
  "ordre": ["or", "stock", "ventes", "metiers", "scans"],
  "libelles": {
    "or": "Or",
    "stock": "Stock",
    "ventes": "Mises en vente",
    "metiers": "Métiers et recettes",
    "scans": "Scans Auctionator"
  },
  "prefixe_decoche": "Si tu la décoches : ",
  "pertes": {
    "stock": "ton stock disparaît du site : « À vendre maintenant », « Les sacoches » et la valeur de tes objets.",
    "ventes": "les objets que tu as mis aux enchères ne comptent plus dans ton stock.",
    "or": "ton or disparaît du site : l’or de tes personnages et le budget des fabrications ne s’affichent plus.",
    "metiers": "tes métiers, tes recettes connues et tes temps de recharge disparaissent : les pages des métiers se vident.",
    "scans": "tes scans ne sont plus envoyés. Les prix déjà reçus restent : ils sont partagés avec la guilde."
  },
  "personnage_decoche": "Si tu décoches un personnage, ce que le site a reçu de lui est effacé, et seul son nom est encore envoyé.",
  "personnages_avertissement": "Seuls les personnages déjà connectés avec l’addon CalimeHV apparaissent ici. Après avoir connecté un nouveau personnage (puis /reload ou déconnexion), la liste se met à jour toute seule si le programme est ouvert et l’envoi automatique coché ; sinon, relance le programme et clique sur « Envoyer »."
};
// RECEPTION-FIN

// The same texts in English. The site is in French only, so these are not compared with it.
var RECEPTION_EN = {
  ordre: RECEPTION.ordre,
  libelles: { or: "Gold", stock: "Stock", ventes: "Listings", metiers: "Professions and recipes", scans: "Auctionator scans" },
  prefixe_decoche: "If you uncheck it: ",
  pertes: {
    stock: "your stock leaves the site: “Sell now”, your bags and the value of your items.",
    ventes: "the items you listed at the auction house no longer count in your stock.",
    or: "your gold leaves the site: your characters' gold and the crafting budget are no longer shown.",
    metiers: "your professions, known recipes and cooldowns disappear: the profession pages go empty.",
    scans: "your scans are no longer sent. Prices already received stay: they are shared with the guild."
  },
  personnage_decoche: "If you uncheck a character, what the site received from it is erased, and only its name is still sent.",
  personnages_avertissement: "Only characters already logged in with the CalimeHV addon appear here. After logging in a new one (then /reload or log out), the list updates by itself if the program is open and automatic sending is on; otherwise restart the program and click “Send”."
};

(function () {
  "use strict";

  // Every visible text of the page. Messages from the Go side arrive already translated.
  var TEXTES = {
    fr: {
      sousTitre: "Envoie tes données au serveur de la guilde", langue: "Langue", jeu: "Dossier du jeu",
      dossier: "Dossier :", pasTrouve: "pas encore trouvé", choisir: "Changer de dossier",
      dernier: "Dernier envoi réussi :", jamais: "jamais", version: "Version :",
      comptes: "Plusieurs dossiers de compte dans le jeu : clique sur le tien.",
      cases: "Ce qui est envoyé",
      casesNote: "Chaque clic est enregistré tout de suite sur le serveur, comme sur le site. Rien ne part du jeu avant « Envoyer » ou, si l'envoi automatique est coché et le programme ouvert, avant le prochain /reload ou la prochaine déconnexion.",
      envoiAuto: "Envoyer automatiquement",
      envoiAutoLigne: "Quand le programme est ouvert, chaque /reload ou déconnexion envoie tes données tout seul.",
      demarrage: "Lancer au démarrage de l'ordinateur",
      demarrageLigne: "CalimeHV s'ouvre tout seul quand tu allumes ta session Windows.",
      personnages: "Personnages à envoyer",
      pasDePersonnages: "Pas encore de personnages. Connecte un personnage avec l’addon, puis clique sur « Envoyer » (ou fais /reload : l'envoi automatique le fait s'il est coché).",
      maj: "Mises à jour", majProgNouv: "Nouvelle version du programme", majProgBtn: "Mettre à jour le programme",
      majProgFait: "Programme mis à jour", majProgRate: "La mise à jour du programme a échoué",
      majProgRelance: "Ferme le programme puis relance-le pour utiliser la nouvelle version.",
      majAddonAbsent: "CalimeHV (addon) : pas installé dans le jeu.", majAddonNouv: "Nouvelle version de l'addon",
      majAddonFait: "Addon à jour", majAddonRate: "La mise à jour de l'addon a échoué", majAddonTitre: "Addon CalimeHV",
      majAddonInstaller: "Installer l'addon", majAddonMettre: "Mettre à jour l'addon",
      majReessayer: "Réessayer", majTelechargement: "Téléchargement…", majInstallation: "Vérification et installation…",
      majGuilde: "Mise à jour des recettes de guilde…",
      majAuctionator: "Auctionator n'est pas installé dans le jeu.", majAuctionatorBtn: "Ouvrir la page d'Auctionator",
      majNonLu: "Les mises à jour n'ont pas pu être lues : vérifie la connexion au serveur.",
      majRechargement: "Si le jeu est ouvert, tape /reload (ou déconnecte-toi) pour que l'addon soit lu.",
      etapes: "Détail de l'envoi", envoyer: "Envoyer", envoiEnCours: "Envoi en cours…", rapport: "Copier le rapport",
      reessayer: "Réessayer", rapportCopie: "Rapport copié.", rapportEchec: "Le rapport n'a pas pu être copié.",
      pretLu: "Coche ce que tu veux envoyer, puis clique sur « Envoyer » (si l'envoi automatique est coché, /reload ou déconnexion envoie tout seul).",
      pasLu: "Lecture impossible pour l'instant : voir le message ci-dessus.",
      attente: "en attente", en_cours: "en cours", fait: "fait", echec: "échec", majInconnue: "version inconnue",
      statutAttente: "Prêt à envoyer", statutEnCours: "Envoi en cours", statutFait: "Envoi réussi",
      statutEchec: "Échec de l'envoi", statutPasLu: "Envoi impossible pour l'instant", separateur: " : ",
      guilde: "Recettes de guilde",
      guildeNote: "Copie les recettes de la guilde dans l'addon CalimeHV (fichier Guilde.lua). L'addon doit être installé. Après le clic, tape /reload dans le jeu.",
      guildeBouton: "Mettre à jour les recettes de guilde", guildeDernier: "Dernière mise à jour :",
      site: "Ouvrir le site ↗"
    },
    en: {
      sousTitre: "Sends your data to the guild server", langue: "Language", jeu: "Game folder",
      dossier: "Folder:", pasTrouve: "not found yet", choisir: "Change folder",
      dernier: "Last successful send:", jamais: "never", version: "Version:",
      comptes: "Several account folders in the game: click yours.",
      cases: "What is sent",
      casesNote: "Each click is saved on the server at once, as on the site. Nothing leaves the game before “Send” or, if automatic sending is on and the program is open, before the next /reload or log out.",
      envoiAuto: "Send automatically",
      envoiAutoLigne: "While the program is open, each /reload or log out sends your data by itself.",
      demarrage: "Start when the computer starts",
      demarrageLigne: "CalimeHV opens by itself when you turn on your Windows session.",
      personnages: "Characters to send",
      pasDePersonnages: "No characters yet. Log in a character with the addon, then click “Send” (or type /reload: automatic sending does it if it is on).",
      maj: "Updates", majProgNouv: "Newer program version", majProgBtn: "Update the program",
      majProgFait: "Program updated", majProgRate: "The program update failed",
      majProgRelance: "Close the program, then start it again to use the new version.",
      majAddonAbsent: "CalimeHV (addon): not installed in the game.", majAddonNouv: "Newer addon version",
      majAddonFait: "Addon up to date", majAddonRate: "The addon update failed", majAddonTitre: "CalimeHV addon",
      majAddonInstaller: "Install the addon", majAddonMettre: "Update the addon",
      majReessayer: "Try again", majTelechargement: "Downloading…", majInstallation: "Checking and installing…",
      majGuilde: "Updating the guild recipes…",
      majAuctionator: "Auctionator is not installed in the game.", majAuctionatorBtn: "Open the Auctionator page",
      majNonLu: "The updates could not be read: check the connection to the server.",
      majRechargement: "If the game is open, type /reload (or log out) so the addon is read.",
      etapes: "Send details", envoyer: "Send", envoiEnCours: "Sending…", rapport: "Copy the report",
      reessayer: "Try again", rapportCopie: "Report copied.", rapportEchec: "The report could not be copied.",
      pretLu: "Tick what you want to send, then click “Send” (if automatic sending is on, /reload or log out sends by itself).",
      pasLu: "Cannot read for now: see the message above.",
      attente: "waiting", en_cours: "running", fait: "done", echec: "failed", majInconnue: "unknown version",
      statutAttente: "Ready to send", statutEnCours: "Sending", statutFait: "Send successful",
      statutEchec: "Send failed", statutPasLu: "Cannot send for now", separateur: ": ",
      guilde: "Guild recipes",
      guildeNote: "Copies the guild recipes into the CalimeHV addon (file Guilde.lua). The addon must be installed. After the click, type /reload in the game.",
      guildeBouton: "Update the guild recipes", guildeDernier: "Last update:",
      site: "Open the website ↗"
    }
  };

  var langue = "fr";
  function textesCases() {
    return langue === "en" ? RECEPTION_EN : RECEPTION;
  }
  var etat = null;
  // Clicks on the boxes and characters are saved one after the other; a refresh waits for them.
  var enAttente = 0;
  var file = Promise.resolve();

  function t(cle) {
    return (TEXTES[langue] && TEXTES[langue][cle]) || TEXTES.fr[cle] || cle;
  }

  function api() {
    return window.go.main.App;
  }

  function el(id) {
    return document.getElementById(id);
  }

  function textes() {
    document.documentElement.lang = langue;
    el("t-sous-titre").textContent = t("sousTitre");
    el("t-langue").textContent = t("langue");
    el("t-jeu").textContent = t("jeu");
    el("t-dossier").textContent = t("dossier");
    el("btn-choisir").textContent = t("choisir");
    el("t-envoi-auto").textContent = t("envoiAuto");
    el("t-envoi-auto-ligne").textContent = t("envoiAutoLigne");
    el("t-demarrage").textContent = t("demarrage");
    el("t-demarrage-ligne").textContent = t("demarrageLigne");
    el("t-cases").textContent = t("cases");
    el("t-cases-note").textContent = t("casesNote");
    el("t-personnages").textContent = t("personnages");
    el("perso-avertissement").textContent = textesCases().personnages_avertissement;
    el("perso-note").textContent = textesCases().personnage_decoche;
    el("t-etapes").textContent = t("etapes");
    el("btn-rapport").textContent = t("rapport");
    el("btn-reessayer").textContent = t("reessayer");
    el("btn-site").textContent = t("site");
    el("t-comptes").textContent = t("comptes");
    el("langue").value = langue;
  }

  function dateEnvoi(secondes) {
    if (!secondes) {
      return t("jamais");
    }
    return new Date(secondes * 1000).toLocaleString(langue === "en" ? "en-GB" : "fr-FR");
  }

  // Draws the top part, the message and the main button.
  function dessinerEtat(e) {
    el("dossier").textContent = e.dossierTrouve ? e.dossierJeu : t("pasTrouve");
    el("dernier").textContent = t("dernier") + " " + dateEnvoi(e.dernierEnvoi);
    el("t-sous-titre").textContent = t("sousTitre");

    var message = el("message");
    message.textContent = e.message || "";
    message.className = e.erreur ? "avis erreur message" : "avis vide message";


    var envoyer = el("btn-envoyer");
    envoyer.textContent = e.occupe ? t("envoiEnCours") : t("envoyer");
    envoyer.disabled = e.occupe || !e.lu || enAttente > 0;
    el("btn-choisir").disabled = e.occupe;
    el("langue").disabled = e.occupe;
    el("btn-rapport").hidden = !e.erreur;
    el("envoi-auto").checked = !!e.envoiAuto;
    // The start-with-computer box is hidden where the system has no such choice.
    el("carte-demarrage").hidden = !e.demarrageDisponible;
    el("demarrage").checked = !!e.demarrage;
    el("btn-reessayer").hidden = e.lu || e.occupe;
    // The site button is shown only when the settings hold a valid server address.
    el("btn-site").hidden = !e.siteDisponible;
    el("statut").textContent = e.lu ? t("pretLu") : t("pasLu");

    var comptes = el("comptes");
    var liste = el("liste-comptes");
    liste.textContent = "";
    comptes.hidden = !(e.comptes && e.comptes.length);
    (e.comptes || []).forEach(function (nom) {
      var bouton = document.createElement("button");
      bouton.type = "button";
      bouton.className = "btn";
      bouton.textContent = nom;
      bouton.addEventListener("click", function () {
        api().ChoisirCompte(nom).then(afficher);
      });
      liste.appendChild(bouton);
    });
  }

  // Draws the send card: always open, with a global state (colour, text), a counter, a bar and the steps.
  function dessinerEtapes(e) {
    var corps = el("etapes");
    corps.textContent = "";
    var total = e.etapes.length;
    var faits = 0;
    var termines = 0;
    var echec = false;
    var enCours = null;
    e.etapes.forEach(function (s) {
      var tr = document.createElement("tr");
      var nom = document.createElement("td");
      nom.textContent = s.nom;
      var state = document.createElement("td");
      state.className = "etat " + s.etat;
      state.textContent = t(s.etat);
      var ligne = document.createElement("td");
      ligne.textContent = s.ligne || "";
      tr.appendChild(nom);
      tr.appendChild(state);
      tr.appendChild(ligne);
      corps.appendChild(tr);
      if (s.etat === "fait") {
        faits++;
        termines++;
      } else if (s.etat === "echec") {
        termines++;
        echec = true;
      }
      if (s.etat === "en_cours" && !enCours) {
        enCours = s;
      }
    });
    if (e.erreur) {
      echec = true;
    }

    // Global state, in this order: busy, failed, all steps done, waiting.
    var global;
    if (e.occupe) {
      global = "en-cours";
    } else if (echec) {
      global = "echec";
    } else if (total > 0 && faits === total) {
      global = "fait";
    } else {
      global = "attente";
    }

    var texte;
    if (global === "en-cours") {
      texte = t("statutEnCours") + (enCours ? t("separateur") + enCours.nom : "");
    } else if (global === "echec") {
      texte = t("statutEchec");
    } else if (global === "fait") {
      texte = t("statutFait");
    } else {
      texte = t("statutAttente");
    }
    // The game files cannot be read: say so, unless a send is running or has failed.
    if (!e.lu && !e.occupe && !echec) {
      texte = t("statutPasLu");
    }

    var carte = el("carte-etapes");
    carte.className = "carte etapes etat-" + global;
    el("envoi-statut").textContent = texte;
    el("envoi-compte").textContent = faits + " / " + total;

    // Share of the steps that are finished (done or failed), in percent.
    var pourcent = total > 0 ? Math.round((termines / total) * 100) : 0;
    el("envoi-remplissage").style.width = pourcent + "%";
    el("envoi-barre").setAttribute("aria-valuenow", String(pourcent));
  }

  // Draws the boxes and characters from the server's values. Each click is saved at once, then drawn again.
  function dessinerReglages(e) {
    el("carte-cases").hidden = !e.reglagesLus;
    el("carte-personnages").hidden = !e.reglagesLus;
    if (!e.reglagesLus) {
      return;
    }

    var boites = el("boites");
    boites.textContent = "";
    textesCases().ordre.forEach(function (cle) {
      var li = document.createElement("li");
      var label = document.createElement("label");
      var cb = document.createElement("input");
      cb.type = "checkbox";
      cb.id = "boite-" + cle;
      cb.checked = !!e.boites[cle];
      cb.disabled = enAttente > 0 || e.occupe;
      cb.addEventListener("change", function () {
        enregistrer(function () {
          return api().ChangerCase(cle, cb.checked);
        });
      });
      label.appendChild(cb);
      var gras = document.createElement("strong");
      gras.textContent = textesCases().libelles[cle];
      label.appendChild(document.createTextNode(" "));
      label.appendChild(gras);
      var perte = document.createElement("p");
      perte.className = "perte";
      perte.textContent = textesCases().prefixe_decoche + textesCases().pertes[cle];
      li.appendChild(label);
      li.appendChild(perte);
      boites.appendChild(li);
    });

    var perso = el("personnages");
    perso.textContent = "";
    el("perso-note").hidden = !(e.personnages && e.personnages.length);
    if (!e.personnages || e.personnages.length === 0) {
      var vide = document.createElement("li");
      vide.className = "vide";
      vide.textContent = t("pasDePersonnages");
      perso.appendChild(vide);
    }
    (e.personnages || []).forEach(function (p) {
      var li = document.createElement("li");
      var label = document.createElement("label");
      var cb = document.createElement("input");
      cb.type = "checkbox";
      cb.checked = !!p.coche;
      cb.disabled = enAttente > 0 || e.occupe;
      cb.addEventListener("change", function () {
        enregistrer(function () {
          return api().ChangerPersonnage(p.cle, cb.checked);
        });
      });
      label.appendChild(cb);
      label.appendChild(document.createTextNode(" " + (p.royaume ? p.nom + " · " + p.royaume : p.nom)));
      li.appendChild(label);
      perso.appendChild(li);
    });
  }

  // The update just clicked: it shows as running at once, before the program answers.
  var majCliquee = "";
  var derniereMaj = null;

  // One update card. It is shown when a version is offered, while it runs, and to give the result.
  function dessinerCarteMaj(nom, c, occupe) {
    var carte = el("carte-maj-" + nom);
    carte.hidden = !c.visible;
    carte.className = "carte attention maj" + (c.rate ? " ratee" : c.fait ? " reussie" : "");
    el("t-maj-" + nom).textContent = c.titre;
    el("maj-" + nom + "-version").textContent = c.version;
    el("maj-" + nom + "-version").hidden = !c.version;

    var suivi = el("maj-" + nom + "-suivi");
    suivi.hidden = !c.enCours;
    // A moving bar while there is no percentage to show.
    var percent = c.etape === "telechargement" && c.pourcent > 0 ? c.pourcent : 0;
    suivi.className = "maj-suivi" + (percent ? "" : " attendre");
    var libelle = c.etape === "installation" ? t("majInstallation") : c.etape === "guilde" ? t("majGuilde") : t("majTelechargement");
    el("maj-" + nom + "-etape").textContent = libelle + (percent ? " " + percent + " %" : "");
    var barre = el("maj-" + nom + "-barre");
    barre.firstElementChild.style.width = percent ? percent + "%" : "";
    barre.setAttribute("aria-valuenow", String(percent));

    var message = el("maj-" + nom + "-message");
    message.textContent = c.message;
    message.hidden = !c.message || c.enCours;
    message.className = "avis message " + (c.rate ? "erreur" : c.fait ? "bien" : "vide");

    var bouton = el("btn-maj-" + nom);
    bouton.textContent = c.rate ? t("majReessayer") : c.bouton;
    bouton.hidden = !c.bouton || c.enCours;
    bouton.disabled = occupe;
  }

  // Draws the two update cards (the program, the addon). Each one only speaks about its own update.
  function dessinerMaj(m, occupe) {
    derniereMaj = { m: m, occupe: occupe };
    el("maj-version-texte").textContent = t("version") + " " + (m.versionProgramme || t("majInconnue"));
    var bloque = occupe || !!m.occupe || !!majCliquee;

    function enCours(nom) {
      return majCliquee === nom || (!!m.occupe && m.cible === nom);
    }

    function message(nom) {
      return m.cible === nom ? m.message || "" : "";
    }

    var progEnCours = enCours("programme");
    var progFait = !!m.programmeInstalle;
    var progRate = !progEnCours && m.cible === "programme" && !!m.erreur;
    var nonLu = !m.lu && !!m.erreur && !m.cible;
    dessinerCarteMaj("programme", {
      visible: nonLu || progEnCours || progFait || !!m.programmeNouvelle || !!message("programme"),
      titre: nonLu ? t("maj") : progRate ? t("majProgRate") : progFait ? t("majProgFait") : t("majProgNouv"),
      version: nonLu ? "" : (m.versionProgramme || t("majInconnue")) + " → " + (m.programmeInstalle || m.programmeNouvelle || ""),
      enCours: progEnCours, etape: m.cible === "programme" ? m.etape : "", pourcent: m.pourcent,
      // Said by the window itself: it must stay after the other update takes the program's message.
      message: nonLu ? t("majNonLu") + " " + (m.message || "") : progFait && !progRate ? t("majProgRelance") : message("programme"),
      fait: progFait, rate: progRate || nonLu,
      bouton: m.programmeNouvelle ? t("majProgBtn") : ""
    }, bloque);

    var addonEnCours = enCours("addon");
    var addonRate = !addonEnCours && m.cible === "addon" && !!m.erreur;
    var addonFait = !addonEnCours && !addonRate && !!m.recharger && !m.addonNouvelle;
    var offert = !!(m.lu && m.addonPublie && m.addonNouvelle);
    var version = "";
    if (offert) {
      version = m.addonPresent ? (m.addonVersion || t("majInconnue")) + " → " + m.addonNouvelle : t("majAddonAbsent");
    } else if (addonFait) {
      version = m.addonVersion || "";
    }
    var texte = message("addon");
    if (addonFait) {
      texte = (texte ? texte + " " : "") + t("majRechargement");
    }
    var auctionator = !!(m.lu && m.auctionatorAbsent);
    dessinerCarteMaj("addon", {
      visible: addonEnCours || addonFait || offert || !!texte || auctionator,
      titre: addonRate ? t("majAddonRate") : addonFait ? t("majAddonFait") : offert && m.addonPresent ? t("majAddonNouv") : t("majAddonTitre"),
      version: version,
      enCours: addonEnCours, etape: m.cible === "addon" ? m.etape : "", pourcent: m.pourcent,
      message: texte, fait: addonFait, rate: addonRate,
      bouton: offert ? (m.addonPresent ? t("majAddonMettre") : t("majAddonInstaller")) : ""
    }, bloque);

    el("maj-auctionator").hidden = !auctionator;
    el("maj-auctionator-texte").textContent = t("majAuctionator");
    el("btn-auctionator").textContent = t("majAuctionatorBtn");
  }

  function lancerMaj(nom, appel) {
    majCliquee = nom;
    // The last state still holds the previous result: the new run starts from nothing.
    var m = Object.assign({}, derniereMaj.m, { cible: nom, etape: "", pourcent: 0, erreur: false, message: "" });
    dessinerMaj(m, derniereMaj.occupe);
    appel().then(function (e) {
      majCliquee = "";
      afficher(e);
    }, function () {
      majCliquee = "";
      api().Etat().then(afficher);
    });
  }

  // Draws the guild recipes part: a button and the last message. The button is off while a write runs.
  function dessinerGuilde(g) {
    el("t-guilde").textContent = t("guilde");
    el("t-guilde-note").textContent = t("guildeNote");
    var bouton = el("btn-guilde");
    bouton.textContent = t("guildeBouton");
    bouton.disabled = !!g.occupe || !!(etat && etat.occupe);
    el("guilde-dernier").textContent = t("guildeDernier") + " " + dateEnvoi(g.dernier);
    var message = el("guilde-message");
    message.textContent = g.message || "";
    message.hidden = !g.message;
    message.className = g.erreur ? "avis erreur message" : "avis bien message";
  }

  // One click on a box or a character: saved on the server at once, then the window shows what the server has.
  function enregistrer(appel) {
    enAttente++;
    file = file.then(appel).then(function (e) {
      enAttente--;
      afficher(e);
    }, function () {
      enAttente--;
      if (etat) {
        afficher(etat);
      }
    });
    return file;
  }

  // Draws everything. When a save runs, the boxes and characters are not drawn from a refresh (see actualiser).
  function afficher(e) {
    etat = e;
    langue = e.langue || "fr";
    textes();
    dessinerEtat(e);
    dessinerEtapes(e);
    dessinerReglages(e);
    dessinerMaj(e.miseAJour || {}, e.occupe);
    dessinerGuilde(e.guilde || {});
  }

  // Reads the server's boxes and characters again: on focus and every 30 s while the window is visible.
  // Skipped while a click is saved or a send runs.
  function actualiser() {
    if (enAttente > 0 || !etat || etat.occupe || document.visibilityState !== "visible") {
      return;
    }
    api().ActualiserReglages().then(function (e) {
      if (enAttente === 0 && !e.occupe) {
        afficher(e);
      }
    });
  }

  function init() {
    el("langue").addEventListener("change", function () {
      var nouvelle = el("langue").value;
      api().DefinirLangue(nouvelle).then(afficher);
    });
    el("btn-choisir").addEventListener("click", function () {
      api().ChoisirDossier().then(afficher);
    });
    el("envoi-auto").addEventListener("change", function () {
      api().ChangerEnvoiAuto(el("envoi-auto").checked).then(afficher);
    });
    el("demarrage").addEventListener("change", function () {
      api().ChangerDemarrage(el("demarrage").checked).then(afficher);
    });
    el("btn-envoyer").addEventListener("click", function () {
      el("btn-envoyer").disabled = true;
      api().Envoyer().then(afficher);
    });
    el("btn-reessayer").addEventListener("click", function () {
      api().Rafraichir().then(afficher);
    });
    el("btn-guilde").addEventListener("click", function () {
      el("btn-guilde").disabled = true;
      api().MettreAJourGuilde().then(afficher);
    });
    el("btn-maj-programme").addEventListener("click", function () {
      lancerMaj("programme", function () {
        return api().MettreAJourProgramme();
      });
    });
    el("btn-maj-addon").addEventListener("click", function () {
      lancerMaj("addon", function () {
        return api().InstallerAddon();
      });
    });
    el("btn-auctionator").addEventListener("click", function () {
      api().OuvrirAuctionator();
    });
    el("btn-site").addEventListener("click", function () {
      api().OuvrirSite();
    });
    el("btn-rapport").addEventListener("click", function () {
      api().CopierRapport().then(function (ok) {
        el("statut").textContent = ok ? t("rapportCopie") : t("rapportEchec");
      });
    });

    // The Go side tells the page when a step changes or the send ends.
    window.runtime.EventsOn("maj", function () {
      api().Etat().then(function (e) {
        if (enAttente > 0) {
          // A click is being saved: keep the boxes as the member left them, draw the rest.
          var boites = etat ? etat.boites : e.boites;
          var personnages = etat ? etat.personnages : e.personnages;
          afficher(Object.assign({}, e, { boites: boites, personnages: personnages }));
        } else {
          afficher(e);
        }
      });
    });

    setInterval(actualiser, 30000);
    document.addEventListener("visibilitychange", actualiser);
    window.addEventListener("focus", actualiser);

    api().Rafraichir().then(afficher);
  }

  document.addEventListener("DOMContentLoaded", init);
})();

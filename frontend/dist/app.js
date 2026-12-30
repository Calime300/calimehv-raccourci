// Window logic: draws the state sent by the Go side and sends the member's clicks back to it.
// Only textContent is used for text that comes from the server or the game files.
(function () {
  "use strict";

  // Every visible text of the page. Messages from the Go side arrive already translated.
  var TEXTES = {
    fr: {
      langue: "Langue", jeu: "Dossier du jeu", dossier: "Dossier :", pasTrouve: "pas encore trouvé",
      choisir: "Choisir le dossier", dernier: "Dernier envoi réussi :", jamais: "jamais",
      etapes: "Étapes", cases: "Ce qui est envoyé au serveur", personnages: "Personnages à envoyer",
      compteChoix: "Plusieurs dossiers de compte dans le jeu : clique sur le tien.", envoyer: "Envoyer", rapport: "Copier le rapport", reessayer: "Réessayer",
      rapportCopie: "Rapport copié.", rapportEchec: "Le rapport n'a pas pu être copié.",
      rechargement: "Choix.lua a été écrit. Dans le jeu, tape /reload (ou déconnecte-toi) pour que l'addon le lise.",
      attente: "en attente", en_cours: "en cours", fait: "fait", echec: "échec",
      stock: "Stock (sacs et banque)",
      stockDesc: "Décoché : le serveur efface le stock déjà envoyé.",
      ventes: "Ventes (objets en vente)",
      ventesDesc: "Décoché : les ventes déjà envoyées sont effacées.",
      or: "Or", orDesc: "Décoché : l'or déjà envoyé est effacé.",
      metiers: "Métiers (métiers et recettes)",
      metiersDesc: "Décoché : les métiers déjà envoyés sont effacés.",
      scans: "Scans (fichier Auctionator)",
      scansDesc: "Décoché : les prix déjà partagés restent ; rien de nouveau n'est envoyé.",
      majTitre: "Mises à jour", majVersion: "Version de ce programme :",
      majProgNouv: "Nouvelle version du programme :", majProgBtn: "Mettre à jour le programme",
      majProgAucun: "Aucun programme publié pour ce système pour l'instant.",
      majAddonAbsent: "CalimeHV (addon) : pas installé dans le jeu.",
      majAddonNouv: "Addon CalimeHV : mise à jour disponible.",
      majAddonInstaller: "Installer l'addon", majAddonMettre: "Mettre à jour l'addon",
      majAddonAJour: "Addon CalimeHV : à jour.", majAddonAucun: "Aucun addon publié pour l'instant.",
      majAuctionator: "Auctionator n'est pas installé dans le jeu.",
      majAuctionatorBtn: "Ouvrir la page d'Auctionator",
      majRechargement: "Addon mis à jour. Si le jeu est ouvert, tape /reload (ou déconnecte-toi) pour que l'addon le lise.",
      majNonLu: "Les mises à jour n'ont pas pu être lues : vérifie la connexion au serveur.",
      majInconnue: "version inconnue"
    },
    en: {
      langue: "Language", jeu: "Game folder", dossier: "Folder:", pasTrouve: "not found yet",
      choisir: "Choose the folder", dernier: "Last successful send:", jamais: "never",
      etapes: "Steps", cases: "What is sent to the server", personnages: "Characters to send",
      compteChoix: "Several account folders in the game: click yours.", envoyer: "Send", rapport: "Copy the report", reessayer: "Try again",
      rapportCopie: "Report copied.", rapportEchec: "The report could not be copied.",
      rechargement: "Choix.lua was written. In the game, type /reload (or log out) so the addon reads it.",
      attente: "waiting", en_cours: "running", fait: "done", echec: "failed",
      stock: "Stock (bags and bank)",
      stockDesc: "Unchecked: the server erases the stock already sent.",
      ventes: "Sales (auction items)",
      ventesDesc: "Unchecked: the sales already sent are erased.",
      or: "Gold", orDesc: "Unchecked: the gold already sent is erased.",
      metiers: "Professions (professions and recipes)",
      metiersDesc: "Unchecked: the professions already sent are erased.",
      scans: "Scans (Auctionator file)",
      scansDesc: "Unchecked: prices already shared stay; nothing new is sent.",
      majTitre: "Updates", majVersion: "Version of this program:",
      majProgNouv: "Newer program version:", majProgBtn: "Update the program",
      majProgAucun: "No program published for this system yet.",
      majAddonAbsent: "CalimeHV (addon): not installed in the game.",
      majAddonNouv: "CalimeHV addon: an update is available.",
      majAddonInstaller: "Install the addon", majAddonMettre: "Update the addon",
      majAddonAJour: "CalimeHV addon: up to date.", majAddonAucun: "No addon published yet.",
      majAuctionator: "Auctionator is not installed in the game.",
      majAuctionatorBtn: "Open the Auctionator page",
      majRechargement: "Addon updated. If the game is open, type /reload (or log out) so the addon reads it.",
      majNonLu: "The updates could not be read: check the connection to the server.",
      majInconnue: "unknown version"
    }
  };
  var BOITES = ["or", "stock", "ventes", "metiers", "scans"];

  var langue = "fr";
  var etat = null;
  // What the member has on screen: the boxes and characters as they are, and as the server had them.
  var forme = { boites: {}, coches: {} };
  var base = { boites: {}, coches: {} };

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
    el("t-langue").textContent = t("langue");
    el("t-jeu").textContent = t("jeu");
    el("t-dossier").textContent = t("dossier");
    el("btn-choisir").textContent = t("choisir");
    el("t-etapes").textContent = t("etapes");
    el("t-cases").textContent = t("cases");
    el("t-personnages").textContent = t("personnages");
    el("t-comptes").textContent = t("compteChoix");
    el("btn-envoyer").textContent = t("envoyer");
    el("btn-rapport").textContent = t("rapport");
    el("btn-reessayer").textContent = t("reessayer");
    el("langue").value = langue;
  }

  function dateEnvoi(secondes) {
    if (!secondes) {
      return t("jamais");
    }
    return new Date(secondes * 1000).toLocaleString(langue === "en" ? "en-GB" : "fr-FR");
  }

  // Draws the steps, the message and the buttons. Does not touch what the member is ticking.
  function dessinerEtat(e) {
    etat = e;
    el("dossier").textContent = e.dossierTrouve ? e.dossierJeu : t("pasTrouve");
    el("dernier").textContent = t("dernier") + " " + dateEnvoi(e.dernierEnvoi);

    var message = el("message");
    message.textContent = e.message || "";
    message.className = e.erreur ? "message erreur" : "message";

    var rech = el("rechargement");
    rech.textContent = t("rechargement");
    rech.hidden = !e.rechargement;

    var corps = el("etapes");
    corps.textContent = "";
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
    });

    el("btn-envoyer").disabled = e.occupe || !e.lu;
    el("btn-choisir").disabled = e.occupe;
    el("langue").disabled = e.occupe;
    el("btn-rapport").hidden = !e.erreur;
    el("btn-reessayer").hidden = e.lu || e.occupe;
    el("formulaire").hidden = !e.lu; // unread boxes must not look unchecked
    dessinerMaj(e.miseAJour || {}, e.occupe);
  }

  // Draws the update part: the program and the addon are offered, never installed without a click.
  function dessinerMaj(m, occupe) {
    el("t-maj").textContent = t("majTitre");
    el("maj-version").textContent = t("majVersion") + " " + (m.versionProgramme || "");

    var liste = el("maj-liste");
    liste.textContent = "";
    function ligne(texte, libelle, action) {
      var li = document.createElement("li");
      li.appendChild(document.createTextNode(texte));
      if (libelle) {
        var bouton = document.createElement("button");
        bouton.type = "button";
        bouton.textContent = libelle;
        bouton.disabled = occupe || !!m.occupe;
        bouton.addEventListener("click", action);
        li.appendChild(document.createTextNode(" "));
        li.appendChild(bouton);
      }
      liste.appendChild(li);
    }

    if (!m.lu) {
      ligne(t("majNonLu"), "", null);
    } else {
      if (m.programmeNouvelle) {
        ligne(t("majProgNouv") + " " + m.programmeNouvelle, t("majProgBtn"), function () {
          api().MettreAJourProgramme().then(function (e) {
            afficher(e, false);
          });
        });
      } else if (!m.programmePubliee) {
        ligne(t("majProgAucun"), "", null);
      }

      if (!m.addonPublie) {
        ligne(t("majAddonAucun"), "", null);
      } else if (m.addonNouvelle) {
        if (m.addonPresent) {
          ligne(t("majAddonNouv") + " " + m.addonNouvelle + " (" + (m.addonVersion || t("majInconnue")) + ")",
            t("majAddonMettre"), installerAddon);
        } else {
          ligne(t("majAddonAbsent"), t("majAddonInstaller"), installerAddon);
        }
      } else {
        ligne(t("majAddonAJour"), "", null);
      }

      if (m.auctionatorAbsent) {
        ligne(t("majAuctionator"), t("majAuctionatorBtn"), function () {
          api().OuvrirAuctionator();
        });
      }
    }

    var message = el("maj-message");
    message.textContent = m.message || "";
    message.hidden = !m.message;
    message.className = m.erreur ? "message erreur" : "message";
    el("maj-rechargement").textContent = t("majRechargement");
    el("maj-rechargement").hidden = !m.recharger;
  }

  function installerAddon() {
    api().InstallerAddon().then(function (e) {
      afficher(e, false);
    });
  }

  // Draws the boxes and characters from what the member has ticked.
  function dessinerFormulaire() {
    var boites = el("boites");
    boites.textContent = "";
    BOITES.forEach(function (cle) {
      var li = document.createElement("li");
      var label = document.createElement("label");
      var cb = document.createElement("input");
      cb.type = "checkbox";
      cb.id = "boite-" + cle;
      cb.checked = !!forme.boites[cle];
      cb.addEventListener("change", function () {
        forme.boites[cle] = cb.checked;
      });
      label.appendChild(cb);
      label.appendChild(document.createTextNode(" " + t(cle)));
      var desc = document.createElement("small");
      desc.textContent = t(cle + "Desc");
      li.appendChild(label);
      li.appendChild(desc);
      boites.appendChild(li);
    });

    var perso = el("personnages");
    perso.textContent = "";
    (etat.personnages || []).forEach(function (p) {
      var li = document.createElement("li");
      var label = document.createElement("label");
      var cb = document.createElement("input");
      cb.type = "checkbox";
      cb.checked = !!forme.coches[p.cle];
      cb.addEventListener("change", function () {
        forme.coches[p.cle] = cb.checked;
      });
      label.appendChild(cb);
      var nom = p.royaume ? p.nom + " - " + p.royaume : p.nom;
      label.appendChild(document.createTextNode(" " + nom));
      li.appendChild(label);
      perso.appendChild(li);
    });

    // The account folders to pick from, when the member has to choose one (several folders, no rule picks one).
    var comptes = el("comptes");
    var liste = el("liste-comptes");
    liste.textContent = "";
    comptes.hidden = !(e.comptes && e.comptes.length);
    (e.comptes || []).forEach(function (nom) {
      var li = document.createElement("li");
      var bouton = document.createElement("button");
      bouton.type = "button";
      bouton.textContent = nom;
      bouton.addEventListener("click", function () {
        api().ChoisirCompte(nom).then(function (r) {
          afficher(r, true);
        });
      });
      li.appendChild(bouton);
      liste.appendChild(li);
    });
  }

  // Takes the server's values as the new starting point (on start, after a folder change).
  function reprendre(e) {
    base = { boites: {}, coches: {} };
    forme = { boites: {}, coches: {} };
    if (e.lu) {
      BOITES.forEach(function (cle) {
        base.boites[cle] = !!e.boites[cle];
      });
      (e.personnages || []).forEach(function (p) {
        base.coches[p.cle] = p.coche;
      });
      forme = JSON.parse(JSON.stringify(base));
    }
  }

  function afficher(e, reprise) {
    langue = e.langue || "fr";
    textes();
    if (reprise) {
      reprendre(e);
    }
    dessinerEtat(e);
    dessinerFormulaire();
  }

  function envoyer() {
    var boites = {};
    BOITES.forEach(function (cle) {
      boites[cle] = !!forme.boites[cle];
    });
    // Only the characters whose checkbox changed are sent.
    var coches = {};
    Object.keys(forme.coches).forEach(function (cle) {
      if (forme.coches[cle] !== base.coches[cle]) {
        coches[cle] = forme.coches[cle];
      }
    });
    el("btn-envoyer").disabled = true;
    api().Envoyer(boites, coches).then(function (e) {
      afficher(e, false);
    });
  }

  function init() {
    el("langue").addEventListener("change", function () {
      var nouvelle = el("langue").value;
      api().DefinirLangue(nouvelle).then(function (e) {
        afficher(e, false);
      });
    });
    el("btn-choisir").addEventListener("click", function () {
      api().ChoisirDossier().then(function (e) {
        afficher(e, true);
      });
    });
    el("btn-envoyer").addEventListener("click", envoyer);
    el("btn-reessayer").addEventListener("click", function () {
      api().Rafraichir().then(function (e) {
        afficher(e, true);
      });
    });
    el("btn-rapport").addEventListener("click", function () {
      api().CopierRapport().then(function (ok) {
        el("statut").textContent = ok ? t("rapportCopie") : t("rapportEchec");
      });
    });

    // The Go side tells the page when a step changes or the send ends.
    window.runtime.EventsOn("maj", function () {
      api().Etat().then(function (e) {
        var etaitOccupe = etat && etat.occupe;
        dessinerEtat(e);
        if (etaitOccupe && !e.occupe && !e.erreur) {
          // The send worked: what was ticked is now what the server has.
          base = JSON.parse(JSON.stringify(forme));
          dessinerFormulaire();
        }
      });
    });

    api().Rafraichir().then(function (e) {
      afficher(e, true);
    });
  }

  document.addEventListener("DOMContentLoaded", init);
})();

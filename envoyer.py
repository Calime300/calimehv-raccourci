#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Send the CalimeHV SavedVariables files to the CalimeHV server (test version).

Standard library only (Python 3).
The game folder is READ ONLY: this script never writes, renames or creates
anything there. Its files are only opened for reading and their size and
modification time are checked.

Files kept next to this script (all git-ignored):
  config.json  remembered --jeu and --serveur
  jeton.txt    the token (never printed)
  etat.json    sha256 of the last successful send, per file
"""

import argparse
import gzip
import hashlib
import http.client
import ipaddress
import json
import os
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

APP_DIR = Path(__file__).resolve().parent
SERVEUR_DEFAUT = "http://localhost:8766"
TAILLE_MAX_COMPRESSEE = 8 * 1024 * 1024  # 8 MB for the compressed body
DELAI_SECONDES = 60
# (kind used in the URL, file name inside WTF/Account/<account>/SavedVariables/)
FICHIERS = (("addon", "CalimeHV.lua"), ("auctionator", "Auctionator.lua"))
FICHIER_CONFIG = "config.json"
FICHIER_JETON = "jeton.txt"
FICHIER_ETAT = "etat.json"

MESSAGES_HTTP = {
    400: "Requête refusée par le serveur (400).",
    401: "Jeton refusé par le serveur (401). Relancez --enregistrer-jeton.",
    403: "Accès refusé par le serveur (403).",
    413: "Fichier trop gros pour le serveur (413).",
    422: "Contenu refusé par le serveur (422).",
}


class ErreurEnvoi(Exception):
    """An error with a short French message for the user. Never contains the token."""


# ---------------------------------------------------------------- small files

def lire_json(chemin, defaut):
    """Read a JSON object from a file, or return the default if it does not exist."""
    try:
        with open(chemin, "r", encoding="utf-8") as f:
            donnees = json.load(f)
    except FileNotFoundError:
        return defaut
    except (OSError, ValueError):
        raise ErreurEnvoi(f"Le fichier {chemin.name} est illisible. Supprimez-le puis recommencez.")
    if not isinstance(donnees, dict):
        raise ErreurEnvoi(f"Le fichier {chemin.name} est mal formé. Supprimez-le puis recommencez.")
    return donnees


def ecrire_fichier_texte(chemin, texte):
    """Write a file through a temporary file, so an interrupted write keeps the old one."""
    tmp = chemin.parent / (chemin.name + ".tmp")
    with open(tmp, "w", encoding="utf-8", newline="\n") as f:
        f.write(texte)
    os.replace(tmp, chemin)


def ecrire_json(chemin, donnees):
    ecrire_fichier_texte(chemin, json.dumps(donnees, indent=2, ensure_ascii=False) + "\n")


# ---------------------------------------------------------------- server address

def hote_local_ou_prive(hote):
    """True for localhost, loopback and private LAN IP addresses."""
    if hote == "localhost":
        return True
    try:
        ip = ipaddress.ip_address(hote)
    except ValueError:
        return False
    return ip.is_loopback or (ip.is_private and not ip.is_unspecified)


def verifier_serveur(adresse):
    """Return the server address without a trailing slash, or raise ErreurEnvoi.

    Plain http is allowed only for localhost, 127.0.0.1, ::1 and private LAN IPs.
    Anything else must use https.
    """
    adresse = (adresse or "").strip()
    try:
        morceaux = urllib.parse.urlsplit(adresse)
        hote = morceaux.hostname
    except ValueError:
        raise ErreurEnvoi("Adresse du serveur invalide.") from None
    if morceaux.scheme not in ("http", "https") or not hote:
        raise ErreurEnvoi("Adresse du serveur invalide. Exemple : https://serveur.exemple.fr")
    if morceaux.query or morceaux.fragment:
        raise ErreurEnvoi("Adresse du serveur invalide : pas de ? ni de # dans l'adresse.")
    if morceaux.scheme == "http" and not hote_local_ou_prive(hote):
        raise ErreurEnvoi(
            "Adresse en http refusée : seuls localhost et le réseau local sont permis. Utilisez https."
        )
    return adresse.rstrip("/")


# ---------------------------------------------------------------- sending

class _PasDeRedirection(urllib.request.HTTPRedirectHandler):
    """Refuse every redirect, so the token is never sent to another address."""

    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise ErreurEnvoi(
            f"Le serveur répond par une redirection ({code}). Envoi arrêté, le jeton n'a pas été renvoyé."
        )


def message_http(code, corps):
    """Short French message for an HTTP error answer."""
    texte = None
    try:
        donnees = json.loads(corps.decode("utf-8"))
        if isinstance(donnees, dict) and isinstance(donnees.get("error"), str):
            texte = donnees["error"].strip()
    except (ValueError, UnicodeDecodeError, AttributeError):
        texte = None
    if texte:
        return f"{texte} ({code})"
    return MESSAGES_HTTP.get(code, f"Erreur {code} du serveur.")


def envoyer_un_fichier(serveur, jeton, genre, corps_gz, mtime):
    """POST one gzipped file. Return the parsed answer, or raise ErreurEnvoi."""
    requete = urllib.request.Request(
        f"{serveur}/api/envoi/{genre}",
        data=corps_gz,
        method="POST",
        headers={
            "Authorization": "Bearer " + jeton,
            "Content-Encoding": "gzip",
            "Content-Type": "application/octet-stream",
            "X-Fichier-Modifie": str(mtime),
            "User-Agent": "envoyer.py (test)",
        },
    )
    opener = urllib.request.build_opener(_PasDeRedirection)
    try:
        with opener.open(requete, timeout=DELAI_SECONDES) as reponse:
            contenu = reponse.read()
    except urllib.error.HTTPError as e:
        try:
            corps = e.read()
        except (OSError, http.client.HTTPException):
            corps = b""
        raise ErreurEnvoi(message_http(e.code, corps)) from None
    except urllib.error.URLError:
        raise ErreurEnvoi("Serveur injoignable. Vérifiez l'adresse et que le serveur tourne.") from None
    except (OSError, http.client.HTTPException):
        raise ErreurEnvoi("Délai dépassé ou connexion coupée pendant l'envoi.") from None

    try:
        reponse_json = json.loads(contenu.decode("utf-8"))
    except (ValueError, UnicodeDecodeError):
        raise ErreurEnvoi("Réponse du serveur illisible.") from None
    if not isinstance(reponse_json, dict) or reponse_json.get("ok") is not True:
        raise ErreurEnvoi("Réponse inattendue du serveur.")
    return reponse_json


def lire_fichier_stable(chemin):
    """Read a whole file. Refuse if its size or mtime changed while reading."""
    try:
        avant = chemin.stat()
        with open(chemin, "rb") as f:
            donnees = f.read()
        apres = chemin.stat()
    except OSError:
        raise ErreurEnvoi("fichier introuvable ou illisible.") from None
    if (avant.st_size, avant.st_mtime_ns) != (apres.st_size, apres.st_mtime_ns) or len(donnees) != avant.st_size:
        raise ErreurEnvoi(
            "le fichier a changé pendant la lecture (le jeu écrit peut-être dedans). Réessayez dans un instant."
        )
    return donnees, int(avant.st_mtime)


def envoyer_fichier(genre, nom_fichier, chemin, nom_compte, serveur, jeton, etat, force, dossier):
    """Send one file if it changed since the last successful send.

    Raise ErreurEnvoi on failure; then etat.json keeps the old entry.
    """
    donnees, mtime = lire_fichier_stable(chemin)
    empreinte = hashlib.sha256(donnees).hexdigest()
    if not force and etat.get(genre, {}).get("sha256") == empreinte:
        print(f"{nom_fichier} : rien de nouveau depuis le dernier envoi, rien envoyé.")
        return

    corps_gz = gzip.compress(donnees, mtime=0)
    if len(corps_gz) > TAILLE_MAX_COMPRESSEE:
        raise ErreurEnvoi("fichier trop gros (plus de 8 Mo compressé), rien envoyé.")

    reponse = envoyer_un_fichier(serveur, jeton, genre, corps_gz, mtime)

    etat[genre] = {"sha256": empreinte, "envoye_le": int(time.time()), "compte": nom_compte}
    ecrire_json(dossier / FICHIER_ETAT, etat)

    if reponse.get("changed") is True:
        print(f"{nom_fichier} : envoyé, le serveur a mis ses données à jour.")
    else:
        print(f"{nom_fichier} : envoyé, le serveur avait déjà ces données.")
    bilan = reponse.get("summary")
    if isinstance(bilan, dict) and bilan:
        morceaux = []
        for cle, valeur in bilan.items():
            if not isinstance(valeur, (int, float, str, bool)):
                valeur = json.dumps(valeur, ensure_ascii=False)
            morceaux.append(f"{cle} : {valeur}")
        print("  Bilan : " + ", ".join(morceaux))


# ---------------------------------------------------------------- game folder (read only)

def choisir_compte(jeu, compte_demande):
    """Return (account name, {kind: path}, number of complete accounts found).

    Without --compte, the account whose pair of files was modified most recently wins.
    """
    racine = jeu / "WTF" / "Account"
    if not racine.is_dir():
        raise ErreurEnvoi("Dossier WTF\\Account introuvable. Vérifiez le chemin donné avec --jeu.")
    try:
        if compte_demande:
            if not (racine / compte_demande).is_dir():
                raise ErreurEnvoi(f"Compte « {compte_demande} » introuvable dans le dossier du jeu.")
            noms = [compte_demande]
        else:
            noms = [d.name for d in racine.iterdir() if d.is_dir() and d.name.lower() != "savedvariables"]
    except OSError:
        raise ErreurEnvoi("Impossible de lire le dossier WTF\\Account.") from None

    candidats = []
    for nom in noms:
        dossier_sv = racine / nom / "SavedVariables"
        fichiers = {genre: dossier_sv / fichier for genre, fichier in FICHIERS}
        if all(p.is_file() for p in fichiers.values()):
            recent = max(p.stat().st_mtime for p in fichiers.values())
            candidats.append((recent, nom, fichiers))
    if not candidats:
        if compte_demande:
            raise ErreurEnvoi(
                f"Le compte « {compte_demande} » n'a pas CalimeHV.lua et Auctionator.lua dans SavedVariables."
            )
        raise ErreurEnvoi("Aucun compte avec CalimeHV.lua et Auctionator.lua dans SavedVariables.")
    candidats.sort(key=lambda c: c[0], reverse=True)
    _, nom, fichiers = candidats[0]
    return nom, fichiers, len(candidats)


# ---------------------------------------------------------------- token

def enregistrer_jeton(dossier, flux):
    """Read the token from standard input and save it. Never print it."""
    if flux is None or (hasattr(flux, "isatty") and flux.isatty()):
        raise ErreurEnvoi("Aucun jeton reçu. Faites-le passer dans l'entrée standard, par exemple avec un tube.")
    brut = flux.read()
    if isinstance(brut, str):
        brut = brut.encode("utf-8")
    try:
        texte = brut.decode("utf-8-sig")  # utf-8-sig drops a leading BOM
    except UnicodeDecodeError:
        raise ErreurEnvoi("Le jeton reçu n'est pas du texte UTF-8. Rien n'a été enregistré.") from None
    jeton = texte.strip().strip("\ufeff").strip()
    if not jeton or len(jeton.split()) != 1:
        raise ErreurEnvoi("Jeton vide ou mal formé. Rien n'a été enregistré.")
    ecrire_fichier_texte(dossier / FICHIER_JETON, jeton + "\n")


def lire_jeton(dossier):
    try:
        with open(dossier / FICHIER_JETON, "rb") as f:
            texte = f.read().decode("utf-8-sig").strip()
    except FileNotFoundError:
        raise ErreurEnvoi(
            "Pas de jeton enregistré. Lancez --enregistrer-jeton avec le jeton reçu sur l'entrée standard."
        ) from None
    except (OSError, UnicodeDecodeError):
        raise ErreurEnvoi("Le fichier de jeton est illisible. Relancez --enregistrer-jeton.") from None
    if not texte:
        raise ErreurEnvoi("Le fichier de jeton est vide. Relancez --enregistrer-jeton.")
    return texte


# ---------------------------------------------------------------- main

def construire_parseur():
    parseur = argparse.ArgumentParser(
        description="Envoie CalimeHV.lua et Auctionator.lua au serveur CalimeHV (version de test)."
    )
    parseur.add_argument("--jeu", metavar="DOSSIER",
                         help="dossier du jeu (celui qui contient WTF), mémorisé dans config.json")
    parseur.add_argument("--compte", metavar="NOM",
                         help="compte à utiliser s'il y en a plusieurs (sinon le plus récemment modifié)")
    parseur.add_argument("--serveur", metavar="URL",
                         help=f"adresse du serveur (défaut {SERVEUR_DEFAUT}), mémorisée dans config.json")
    parseur.add_argument("--enregistrer-jeton", action="store_true",
                         help="lit le jeton sur l'entrée standard et le sauvegarde (il n'est jamais affiché)")
    parseur.add_argument("--force", action="store_true",
                         help="renvoie les fichiers même si rien n'a changé")
    return parseur


def executer(args, dossier, flux_entree):
    config = lire_json(dossier / FICHIER_CONFIG, {})
    config_change = False

    # Check everything before remembering anything.
    if args.serveur is not None:
        config["serveur"] = verifier_serveur(args.serveur)
        config_change = True
    if args.jeu is not None:
        jeu_donne = Path(os.path.abspath(args.jeu))
        if not jeu_donne.is_dir():
            raise ErreurEnvoi("Le dossier donné avec --jeu n'existe pas.")
        config["jeu"] = str(jeu_donne)
        config_change = True
    if config_change:
        ecrire_json(dossier / FICHIER_CONFIG, config)

    if args.enregistrer_jeton:
        enregistrer_jeton(dossier, flux_entree)
        print("Jeton enregistré. Il n'est pas affiché.")
        return 0

    serveur = verifier_serveur(config.get("serveur") or SERVEUR_DEFAUT)
    jeu_memorise = config.get("jeu")
    if not jeu_memorise:
        raise ErreurEnvoi("Dossier du jeu inconnu. Lancez une fois avec --jeu LE_DOSSIER_DU_JEU.")
    jeu = Path(jeu_memorise)
    if not jeu.is_dir():
        raise ErreurEnvoi("Le dossier du jeu mémorisé n'existe plus. Relancez avec --jeu.")

    nom_compte, fichiers, nb_comptes = choisir_compte(jeu, args.compte)
    if nb_comptes > 1 and not args.compte:
        print(f"{nb_comptes} comptes trouvés : je prends le plus récemment modifié.")
    print(f"Compte utilisé : {nom_compte}")

    jeton = lire_jeton(dossier)
    etat = lire_json(dossier / FICHIER_ETAT, {})

    tout_envoye = True
    for genre, nom_fichier in FICHIERS:
        try:
            envoyer_fichier(genre, nom_fichier, fichiers[genre], nom_compte, serveur,
                            jeton, etat, args.force, dossier)
        except ErreurEnvoi as e:
            tout_envoye = False
            print(f"{nom_fichier} : échec. {e} L'ancien état est gardé.")
    return 0 if tout_envoye else 1


def main(argv=None, dossier=None, flux_entree=None):
    """Run the script. Return the exit code (0 only if everything needed was sent)."""
    dossier = Path(dossier) if dossier is not None else APP_DIR
    args = construire_parseur().parse_args(argv)
    try:
        return executer(args, dossier, flux_entree)
    except ErreurEnvoi as e:
        print(f"Erreur : {e}")
        return 1
    except OSError as e:
        print(f"Erreur : impossible d'écrire ou de lire un fichier ({e.strerror or e}).")
        return 1


if __name__ == "__main__":
    for flux in (sys.stdout, sys.stderr):
        try:
            flux.reconfigure(encoding="utf-8", errors="replace")
        except (AttributeError, ValueError):
            pass
    sys.exit(main(sys.argv[1:], flux_entree=getattr(sys.stdin, "buffer", None)))

# -*- coding: utf-8 -*-
"""Tests for envoyer.py. Run from the repository root with: python -m unittest

Only temporary folders and a fake HTTP server on 127.0.0.1 are used.
"""

import contextlib
import gzip
import hashlib
import http.server
import io
import json
import os
import shutil
import sys
import tempfile
import threading
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))
import envoyer  # noqa: E402

TOKEN = "jeton-de-test-0123456789"  # fake token, used only in tests


class GestionnaireFaux(http.server.BaseHTTPRequestHandler):
    """Fake server: records requests and answers with the configured reply."""

    def do_POST(self):
        longueur = int(self.headers.get("Content-Length") or 0)
        corps = self.rfile.read(longueur)
        srv = self.server
        srv.requetes.append({
            "chemin": self.path,
            "entetes": {k.lower(): v for k, v in self.headers.items()},
            "corps": corps,
        })
        if srv.redirection:
            self.send_response(302)
            self.send_header("Location", srv.redirection)
            self.send_header("Content-Length", "0")
            self.end_headers()
            return
        if srv.tronquer:
            # Announce 1000 bytes, send 6, then close: the client gets IncompleteRead.
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", "1000")
            self.end_headers()
            self.wfile.write(b'{"ok"')
            return
        charge = json.dumps(srv.reponse).encode("utf-8")
        self.send_response(srv.code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(charge)))
        self.end_headers()
        self.wfile.write(charge)

    def log_message(self, format, *args):
        pass


class FauxServeur(http.server.ThreadingHTTPServer):
    daemon_threads = True

    def __init__(self):
        super().__init__(("127.0.0.1", 0), GestionnaireFaux)
        self.requetes = []
        self.code = 200
        self.reponse = {"ok": True, "changed": True, "summary": {"lignes": 3}}
        self.redirection = None
        self.tronquer = False

    @property
    def adresse(self):
        return f"http://127.0.0.1:{self.server_address[1]}"


def photo(racine):
    """Snapshot of a folder tree: hashes, mtimes and sizes."""
    resultat = {}
    for chemin in sorted(racine.rglob("*")):
        rel = str(chemin.relative_to(racine))
        if chemin.is_file():
            st = chemin.stat()
            resultat[rel] = (hashlib.sha256(chemin.read_bytes()).hexdigest(), st.st_mtime_ns, st.st_size)
        else:
            resultat[rel] = "dossier"
    return resultat


class TestEnvoyer(unittest.TestCase):

    def setUp(self):
        self.tmp = Path(tempfile.mkdtemp(prefix="envoyer_test_"))
        self.addCleanup(shutil.rmtree, self.tmp, True)
        self.app = self.tmp / "app"
        self.app.mkdir()
        self.racine_jeu = self.tmp / "jeu"
        self.serveur = self.demarrer_serveur()
        self.lancer(["--enregistrer-jeton"], flux=io.BytesIO(("\ufeff  " + TOKEN + "\r\n").encode("utf-8")))
        self.ecrire_compte("COMPTE1", b"CalimeHV = {v=1}\n", b"Auctionator = {v=1}\n", 1700000000)

    def demarrer_serveur(self):
        srv = FauxServeur()
        threading.Thread(target=srv.serve_forever, daemon=True).start()
        self.addCleanup(srv.server_close)
        self.addCleanup(srv.shutdown)
        return srv

    def ecrire_compte(self, nom, contenu_addon, contenu_auct, mtime):
        dossier_sv = self.racine_jeu / "WTF" / "Account" / nom / "SavedVariables"
        dossier_sv.mkdir(parents=True, exist_ok=True)
        for fichier, contenu in (("CalimeHV.lua", contenu_addon), ("Auctionator.lua", contenu_auct)):
            chemin = dossier_sv / fichier
            chemin.write_bytes(contenu)
            os.utime(chemin, (mtime, mtime))

    def lancer(self, argv, flux=None):
        sortie = io.StringIO()
        with contextlib.redirect_stdout(sortie):
            code = envoyer.main(argv, dossier=self.app, flux_entree=flux)
        return code, sortie.getvalue()

    def etat(self):
        with open(self.app / "etat.json", encoding="utf-8") as f:
            return json.load(f)

    # -------------------------------------------------- token

    def test_jeton_enregistre_sans_etre_affiche(self):
        code, sortie = self.lancer(["--enregistrer-jeton"], flux=io.BytesIO(b"\xef\xbb\xbf  " + TOKEN.encode() + b"\n"))
        self.assertEqual(code, 0)
        self.assertNotIn(TOKEN, sortie)
        with open(self.app / "jeton.txt", encoding="utf-8") as f:
            self.assertEqual(f.read().strip(), TOKEN)

    def test_jeton_vide_refuse(self):
        dossier = self.tmp / "vide"
        dossier.mkdir()
        with contextlib.redirect_stdout(io.StringIO()):
            code = envoyer.main(["--enregistrer-jeton"], dossier=dossier, flux_entree=io.BytesIO(b"  \n"))
        self.assertEqual(code, 1)
        self.assertFalse((dossier / "jeton.txt").exists())

    def test_sans_jeton_refuse_l_envoi(self):
        dossier = self.tmp / "sans_jeton"
        dossier.mkdir()
        sortie = io.StringIO()
        with contextlib.redirect_stdout(sortie):
            code = envoyer.main(["--jeu", str(self.racine_jeu), "--serveur", self.serveur.adresse], dossier=dossier)
        self.assertEqual(code, 1)
        self.assertEqual(self.serveur.requetes, [])

    # -------------------------------------------------- envoi, inchangé, forcé

    def test_envoi_puis_inchange(self):
        code, sortie = self.lancer(["--jeu", str(self.racine_jeu), "--serveur", self.serveur.adresse])
        self.assertEqual(code, 0, sortie)
        self.assertIn("Compte utilisé : COMPTE1", sortie)
        self.assertEqual([r["chemin"] for r in self.serveur.requetes],
                         ["/api/envoi/addon", "/api/envoi/auctionator"])
        self.assertEqual(set(self.etat()), {"addon", "auctionator"})

        code, sortie = self.lancer([])
        self.assertEqual(code, 0)
        self.assertEqual(len(self.serveur.requetes), 2)
        self.assertIn("rien de nouveau", sortie)

        self.ecrire_compte("COMPTE1", b"CalimeHV = {v=2}\n", b"Auctionator = {v=1}\n", 1700000100)
        code, _ = self.lancer([])
        self.assertEqual(code, 0)
        self.assertEqual(len(self.serveur.requetes), 3)
        self.assertEqual(self.serveur.requetes[2]["chemin"], "/api/envoi/addon")

    def test_entetes_et_corps(self):
        self.lancer(["--jeu", str(self.racine_jeu), "--serveur", self.serveur.adresse])
        premiere = self.serveur.requetes[0]
        self.assertEqual(premiere["entetes"]["authorization"], "Bearer " + TOKEN)
        self.assertEqual(premiere["entetes"]["content-encoding"], "gzip")
        self.assertEqual(premiere["entetes"]["content-type"], "application/octet-stream")
        self.assertEqual(premiere["entetes"]["x-fichier-modifie"], "1700000000")
        self.assertEqual(gzip.decompress(premiere["corps"]), b"CalimeHV = {v=1}\n")

    def test_serveur_dit_inchange(self):
        self.serveur.reponse = {"ok": True, "changed": False, "summary": {}}
        code, sortie = self.lancer(["--jeu", str(self.racine_jeu), "--serveur", self.serveur.adresse])
        self.assertEqual(code, 0)
        self.assertIn("avait déjà ces données", sortie)

    def test_force_renvoie(self):
        self.lancer(["--jeu", str(self.racine_jeu), "--serveur", self.serveur.adresse])
        self.lancer(["--force"])
        self.assertEqual(len(self.serveur.requetes), 4)

    # -------------------------------------------------- erreurs

    def test_erreur_garde_l_ancien_etat(self):
        self.lancer(["--jeu", str(self.racine_jeu), "--serveur", self.serveur.adresse])
        ancien = self.etat()["addon"]["sha256"]

        self.ecrire_compte("COMPTE1", b"CalimeHV = {v=3}\n", b"Auctionator = {v=1}\n", 1700000200)
        self.serveur.code = 422
        self.serveur.reponse = {"error": "Fichier refusé."}
        code, sortie = self.lancer([])
        self.assertEqual(code, 1)
        self.assertIn("Fichier refusé.", sortie)
        self.assertEqual(self.etat()["addon"]["sha256"], ancien)

    def test_erreur_401_message(self):
        self.serveur.code = 401
        self.serveur.reponse = {"error": "Jeton inconnu."}
        code, sortie = self.lancer(["--jeu", str(self.racine_jeu), "--serveur", self.serveur.adresse])
        self.assertEqual(code, 1)
        self.assertIn("Jeton inconnu.", sortie)
        self.assertNotIn(TOKEN, sortie)
        self.assertFalse((self.app / "etat.json").exists())

    def test_fichier_trop_gros_non_envoye(self):
        self.ecrire_compte("COMPTE1", os.urandom(9 * 1024 * 1024), b"Auctionator = {v=1}\n", 1700000000)
        code, _ = self.lancer(["--jeu", str(self.racine_jeu), "--serveur", self.serveur.adresse])
        self.assertEqual(code, 1)
        chemins = [r["chemin"] for r in self.serveur.requetes]
        self.assertNotIn("/api/envoi/addon", chemins)
        self.assertIn("/api/envoi/auctionator", chemins)

    # -------------------------------------------------- adresse du serveur

    def test_http_refuse_hors_reseau(self):
        for adresse in ("http://exemple.com", "http://8.8.8.8:8766"):
            with self.subTest(adresse=adresse), self.assertRaises(envoyer.ErreurEnvoi):
                envoyer.verifier_serveur(adresse)

    def test_adresses_acceptees(self):
        for adresse in ("http://localhost:8766", "http://127.0.0.1:8766", "http://[::1]:8766",
                        "http://192.168.1.20:8766", "https://exemple.com"):
            with self.subTest(adresse=adresse):
                self.assertEqual(envoyer.verifier_serveur(adresse), adresse)

    def test_http_refuse_par_la_commande(self):
        code, _ = self.lancer(["--serveur", "http://exemple.com"])
        self.assertEqual(code, 1)
        self.assertFalse((self.app / "config.json").exists())

    def test_redirection_refusee(self):
        autre = self.demarrer_serveur()
        self.serveur.redirection = autre.adresse + "/api/envoi/addon"
        code, sortie = self.lancer(["--jeu", str(self.racine_jeu), "--serveur", self.serveur.adresse])
        self.assertEqual(code, 1)
        self.assertIn("redirection", sortie)
        self.assertEqual(autre.requetes, [])
        self.assertFalse((self.app / "etat.json").exists())

    # -------------------------------------------------- comptes

    def test_compte_le_plus_recent(self):
        self.ecrire_compte("COMPTE2", b"CalimeHV = {v=9}\n", b"Auctionator = {v=9}\n", 1800000000)
        code, sortie = self.lancer(["--jeu", str(self.racine_jeu), "--serveur", self.serveur.adresse])
        self.assertEqual(code, 0)
        self.assertIn("Compte utilisé : COMPTE2", sortie)
        self.assertEqual(gzip.decompress(self.serveur.requetes[0]["corps"]), b"CalimeHV = {v=9}\n")

    def test_option_compte(self):
        self.ecrire_compte("COMPTE2", b"CalimeHV = {v=9}\n", b"Auctionator = {v=9}\n", 1800000000)
        code, sortie = self.lancer(["--compte", "COMPTE1", "--serveur", self.serveur.adresse,
                                    "--jeu", str(self.racine_jeu)])
        self.assertEqual(code, 0)
        self.assertIn("Compte utilisé : COMPTE1", sortie)

    # -------------------------------------------------- dossier du jeu intact

    def test_dossier_du_jeu_intact(self):
        avant = photo(self.racine_jeu)
        self.lancer(["--jeu", str(self.racine_jeu), "--serveur", self.serveur.adresse])
        self.lancer([])
        self.lancer(["--force"])
        self.assertEqual(photo(self.racine_jeu), avant)

    # -------------------------------------------------- réponse coupée

    def test_reponse_coupee_devient_une_erreur(self):
        self.serveur.tronquer = True
        with self.assertRaises(envoyer.ErreurEnvoi):
            envoyer.envoyer_un_fichier(self.serveur.adresse, TOKEN, "addon", b"x", 1)


if __name__ == "__main__":
    unittest.main()

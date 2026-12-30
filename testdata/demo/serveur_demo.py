"""Fake CalimeHV server for the demo of the program. Standard library only (Python 3).

It answers the routes the program uses, keeps everything in memory and writes what it receives in
./recu/ (next to this file). The characters and the token are invented.

Usage: python serveur_demo.py --acces <jeton> [--port 8765]
"""

import argparse
import gzip
import json
import os
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

PARTIES_STOCK = ("stock",)

RECU = os.path.join(os.path.dirname(os.path.abspath(__file__)), "recu")


class Etat:
    """The member's saved choices, as the real server keeps them (one value per member)."""

    def __init__(self):
        self.verrou = threading.Lock()
        self.boites = {"stock": True, "ventes": True, "or": True, "metiers": True, "scans": True}
        # Only the characters the member chose are listed; any character of the token's file is accepted.
        self.personnages = {}  # key -> {royaume, nom, coche, date}
        self.efface = 0

    def reglages(self):
        return {
            "format": 1,
            "boites": dict(self.boites),
            "personnages": list(self.personnages.values()),
            # The BattleTag without its #1234 part (invented here): the program looks for the folder with this name.
            "nom_battlenet": "Exemple",
            "efface": self.efface,
        }

    def cle(self, royaume, nom):
        return (royaume + "-" + nom) if royaume else nom

    def mettre_boites(self, nouvelles):
        # A box turned off erases its saved parts (the scans box does not erase the prices).
        for nom, valeur in nouvelles.items():
            if nom in self.boites and self.boites[nom] and not valeur and nom != "scans":
                self.efface = int(time.time())
            if nom in self.boites:
                self.boites[nom] = bool(valeur)

    def mettre_personnages(self, liste):
        # The newest date wins; on the same date, unchecked wins.
        for p in liste:
            cle = self.cle(p.get("royaume", ""), p.get("nom", ""))
            actuel = self.personnages.get(cle)
            nouveau = {"royaume": p.get("royaume", ""), "nom": p.get("nom", ""),
                       "coche": bool(p.get("coche")), "date": int(p.get("date", 0))}
            if actuel is None or nouveau["date"] > actuel["date"] or (
                    nouveau["date"] == actuel["date"] and not nouveau["coche"]):
                self.personnages[cle] = nouveau


ETAT = Etat()


class Gestionnaire(BaseHTTPRequestHandler):
    server_version = "CalimeHVDemo"

    def log_message(self, format, *args):
        # The token is never printed.
        print("%s %s" % (self.command, self.path.split("?")[0]))

    def repondre(self, code, corps):
        donnees = json.dumps(corps).encode("utf-8")
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(donnees)))
        self.end_headers()
        self.wfile.write(donnees)

    def jeton_ok(self):
        return self.headers.get("Authorization") == "Bearer " + self.server.acces

    def lire_corps(self):
        longueur = int(self.headers.get("Content-Length") or 0)
        return self.rfile.read(longueur)

    def do_GET(self):
        if not self.jeton_ok():
            return self.repondre(401, {"error": "Jeton absent ou faux."})
        if self.path == "/api/envoi/reglages":
            with ETAT.verrou:
                return self.repondre(200, ETAT.reglages())
        return self.repondre(404, {"error": "Route inconnue."})

    def do_PUT(self):
        if not self.jeton_ok():
            return self.repondre(401, {"error": "Jeton absent ou faux."})
        if self.path != "/api/envoi/reglages":
            return self.repondre(404, {"error": "Route inconnue."})
        try:
            recu = json.loads(self.lire_corps().decode("utf-8"))
        except ValueError:
            return self.repondre(422, {"error": "JSON invalide."})
        with ETAT.verrou:
            if isinstance(recu.get("boites"), dict):
                ETAT.mettre_boites(recu["boites"])
            if isinstance(recu.get("personnages"), list):
                ETAT.mettre_personnages(recu["personnages"])
            return self.repondre(200, ETAT.reglages())

    def do_POST(self):
        if not self.jeton_ok():
            return self.repondre(401, {"error": "Jeton absent ou faux."})
        genre = self.path[len("/api/envoi/"):] if self.path.startswith("/api/envoi/") else ""
        if genre not in ("addon", "auctionator"):
            return self.repondre(404, {"error": "Route inconnue."})
        corps = self.lire_corps()
        if self.headers.get("Content-Encoding") == "gzip":
            try:
                corps = gzip.decompress(corps)
            except OSError:
                return self.repondre(422, {"error": "Gzip invalide."})
        os.makedirs(RECU, exist_ok=True)
        with open(os.path.join(RECU, genre + ".lua"), "wb") as f:
            f.write(corps)
        return self.repondre(200, {"ok": True, "changed": True, "summary": {"octets": len(corps)}})


def main():
    analyseur = argparse.ArgumentParser(description="Fake CalimeHV server (demo).")
    analyseur.add_argument("--acces", required=True, help="access token the program sends (invented)")
    analyseur.add_argument("--port", type=int, default=8765)
    args = analyseur.parse_args()
    serveur = ThreadingHTTPServer(("127.0.0.1", args.port), Gestionnaire)
    serveur.acces = args.acces
    print("Serveur de démonstration sur http://localhost:%d (Ctrl+C pour arrêter)" % args.port)
    try:
        serveur.serve_forever()
    except KeyboardInterrupt:
        pass


if __name__ == "__main__":
    main()

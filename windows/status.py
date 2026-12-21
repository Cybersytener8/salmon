"""Read-only diagnostics. Never print the pairing link, file names or keys."""
import json
import os
import ssl
import subprocess
from pathlib import Path
from urllib.request import build_opener, HTTPSHandler, ProxyHandler


def probe(root):
    ip = (root / "ip").read_text().strip()
    ctx = ssl.create_default_context(cadata=(root / "Salmon.cer").read_bytes())
    client = build_opener(ProxyHandler({}), HTTPSHandler(context=ctx))
    for path, field, expected in [("/v1/health", "status", "ok"),
                                  ("/manifest.webmanifest", "display", "standalone")]:
        with client.open(f"https://{ip}:8443{path}", timeout=3) as response:
            if json.load(response).get(field) != expected:
                raise RuntimeError(f"Unexpected response at {path}")


if __name__ == "__main__":
    root = Path(os.environ["LOCALAPPDATA"]) / "Salmon"
    version = (root / "version").read_text().strip()
    head = subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip()
    print(f"Installed {version[:12]} | checkout {head[:12]}")
    probe(root)
    print("HTTPS OK: health, PWA manifest")
    if version != head:
        print("Installed version differs from checkout. Check Actions and updates.log.")

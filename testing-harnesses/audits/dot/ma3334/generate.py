"""Conditional combined prune candidate. Use only after the individual gates.

This driver composes sources, not producer stamps, and does not publish.
"""
from pathlib import Path
from tempfile import TemporaryDirectory
import hashlib
import subprocess
import sys

SOURCE = "be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9"
PINS = {
    3321: "749689e1168f00cf8e62ffb57e7fd492a69a245e",
    3322: "a9b68718eff2fa6457e3e1dbc6cc0616656e7d65",
    3327: "40869e4552d277f37182d5db249563f608062bd7",
    3331: "3716e11122a7c9539d7f2a87d964f21e33af3dbd",
    3333: "9e00c2d7a958a6bfb7543b27b4b783fd9cf10819",
}
ORDER = (3321, 3322, 3331, 3333)

def git_blob(path):
    data = path.read_bytes()
    return hashlib.sha1(f"blob {len(data)}\0".encode() + data).hexdigest()

def main():
    owner, dest = map(Path, sys.argv[1:])
    root = Path(__file__).resolve().parents[1]
    if git_blob(owner) != SOURCE:
        raise ValueError("wrong pristine DF99/100 source")
    if dest.resolve() == owner.resolve() or dest.is_symlink():
        raise ValueError("keep the pristine owner separate")
    for i, want in PINS.items():
        p = root / f"ma{i}" / "generate.py"
        if git_blob(p) != want:
            raise ValueError(f"MA{i} generator pin mismatch")
    with TemporaryDirectory(dir=dest.parent, prefix=".prune-compose.") as place:
        cur = owner.resolve()
        for i in ORDER:
            p = root / f"ma{i}" / "generate.py"
            nxt = Path(place) / f"ma{i}.go"
            subprocess.run([sys.executable, str(p), str(cur), str(nxt)], check=True)
            if not nxt.is_file() or git_blob(nxt) == git_blob(cur):
                raise RuntimeError(f"MA{i} produced no change")
            cur = nxt
        cur.replace(dest)

if __name__ == "__main__":
    main()

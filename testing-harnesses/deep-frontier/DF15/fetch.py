#!/usr/bin/env python3
"""Fetch the DF15 confirmation fixtures and check every exact object.

fixtures.tsv rows name a wire download and how the object is obtained:
raw (the wire itself), xz (decompressed), tgz:<member>, deb:<member>, or
emojidb:<json object> (a deterministic SQLite database built from that
authentic JSON object by build_emoji_db below).
"""
import argparse, csv, hashlib, io, json, lzma, sqlite3, subprocess, tarfile
from pathlib import Path


def sha(path):
    with open(path, "rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def build_emoji_db(src, dst):
    rows = json.load(open(src, encoding="utf-8"))
    dst.unlink(missing_ok=True)
    db = sqlite3.connect(dst)
    db.execute("PRAGMA page_size=4096")
    db.execute("PRAGMA journal_mode=DELETE")
    db.execute("CREATE TABLE emoji(hexcode TEXT PRIMARY KEY, label TEXT, emoji TEXT, grp INTEGER, subgroup INTEGER, ord INTEGER, version REAL, tags TEXT)")
    db.execute("CREATE TABLE skin(hexcode TEXT, parent TEXT, label TEXT, tone TEXT)")
    for r in rows:
        db.execute("INSERT INTO emoji VALUES(?,?,?,?,?,?,?,?)", (r["hexcode"], r.get("label"), r.get("emoji"), r.get("group"),
                   r.get("subgroup"), r.get("order"), r.get("version"), ",".join(r.get("tags", []))))
        for s in r.get("skins", []):
            db.execute("INSERT INTO skin VALUES(?,?,?,?)", (s["hexcode"], r["hexcode"], s.get("label"), json.dumps(s.get("tone"))))
    db.execute("CREATE INDEX skin_parent ON skin(parent)")
    db.commit()
    db.close()


def obtain(row, wire, target, out):
    how = row["how"]
    if how == "raw":
        target.write_bytes(wire.read_bytes())
    elif how == "xz":
        target.write_bytes(lzma.decompress(wire.read_bytes()))
    elif how.startswith("tgz:"):
        with tarfile.open(wire, "r:gz") as t:
            target.write_bytes(t.extractfile(how[4:]).read())
    elif how.startswith("deb:"):
        with open(target, "wb") as dst, subprocess.Popen(["dpkg-deb", "--fsys-tarfile", wire], stdout=subprocess.PIPE) as d:
            subprocess.run(["tar", "-xOf", "-", how[4:]], stdin=d.stdout, stdout=dst, check=True)
            if d.wait():
                raise RuntimeError("dpkg-deb failed")
    elif how.startswith("emojidb:"):
        build_emoji_db(out / how[8:], target)
    else:
        raise ValueError(how)


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("output", type=Path)
    ap.add_argument("--reverse", action="store_true")
    ap.add_argument("--record", action="store_true", help="print hashes instead of checking them")
    a = ap.parse_args()
    rows = list(csv.DictReader(open(Path(__file__).with_name("fixtures.tsv")), delimiter="\t"))
    a.output.mkdir(parents=True, exist_ok=True)
    # Derived objects need their source first, whatever the order.
    rows.sort(key=lambda r: r["how"].startswith("emojidb:"))
    if a.reverse:
        plain = [r for r in rows if not r["how"].startswith("emojidb:")]
        rows = plain[::-1] + [r for r in rows if r["how"].startswith("emojidb:")][::-1]
    for row in rows:
        target = a.output / row["object"]
        if row["url"] != "-":
            wire = a.output / ("wire-" + row["object"])
            subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "300", row["url"], "-o", wire], check=True)
            if not a.record and sha(wire) != row["wire_sha256"]:
                raise SystemExit(f"{wire.name}: wire digest mismatch")
        else:
            wire = None
        obtain(row, wire, target, a.output)
        got = (target.stat().st_size, sha(target))
        if a.record:
            print(row["object"], sha(wire) if wire else "-", got[0], got[1], sep="\t", flush=True)
        elif got != (int(row["object_bytes"]), row["object_sha256"]):
            raise SystemExit(f"{target.name}: expected {row['object_bytes']} {row['object_sha256']}, got {got}")
        else:
            print(target.name, *got, sep="\t", flush=True)


if __name__ == "__main__":
    main()

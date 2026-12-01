#!/usr/bin/env python3
"""DF17 held-out acquisition (DF16 fetch.py with derived-object recording).

Fetch the DF16 confirmation fixtures and check every exact object.

fixtures.tsv rows name a wire download and how the object is obtained:
raw (the wire itself), xz (decompressed), tgz:<member>, deb:<member>, or
caniusedb:<json object> (a deterministic SQLite database built from that
authentic JSON object by build_caniuse_db below).
"""
import argparse, csv, hashlib, io, json, lzma, sqlite3, subprocess, tarfile
from pathlib import Path


def sha(path):
    with open(path, "rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def build_caniuse_db(src, dst):
    """A deterministic SQLite database from an authentic caniuse data.json."""
    d = json.load(open(src, encoding="utf-8"))
    dst.unlink(missing_ok=True)
    db = sqlite3.connect(dst)
    db.execute("PRAGMA page_size=4096")
    db.execute("PRAGMA journal_mode=DELETE")
    db.execute("CREATE TABLE agent(id TEXT PRIMARY KEY, browser TEXT, prefix TEXT, type TEXT)")
    db.execute("CREATE TABLE feature(id TEXT PRIMARY KEY, title TEXT, status TEXT, spec TEXT, description TEXT)")
    db.execute("CREATE TABLE support(feature TEXT, agent TEXT, version TEXT, flag TEXT)")
    for k in sorted(d["agents"]):
        a = d["agents"][k]
        db.execute("INSERT INTO agent VALUES(?,?,?,?)", (k, a.get("browser"), a.get("prefix"), a.get("type")))
    for k in sorted(d["data"]):
        f = d["data"][k]
        db.execute("INSERT INTO feature VALUES(?,?,?,?,?)", (k, f.get("title"), f.get("status"), f.get("spec"), f.get("description")))
        for ag in sorted(f.get("stats", {})):
            for ver in sorted(f["stats"][ag]):
                db.execute("INSERT INTO support VALUES(?,?,?,?)", (k, ag, ver, f["stats"][ag][ver]))
    db.execute("CREATE INDEX support_agent ON support(agent, version)")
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
    elif how.startswith("caniusedb:"):
        build_caniuse_db(out / how[10:], target)
    else:
        raise ValueError(how)


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("output", type=Path)
    ap.add_argument("--reverse", action="store_true")
    ap.add_argument("--expect", help="acquisition A record every object must match")
    a = ap.parse_args()
    rows = list(csv.DictReader(open(Path(__file__).with_name("fixtures.tsv")), delimiter="\t"))
    a.output.mkdir(parents=True, exist_ok=True)
    # Derived objects need their source first, whatever the order.
    rows.sort(key=lambda r: r["how"].startswith("caniusedb:"))
    if a.reverse:
        plain = [r for r in rows if not r["how"].startswith("caniusedb:")]
        rows = plain[::-1] + [r for r in rows if r["how"].startswith("caniusedb:")][::-1]
    expect = {}
    if a.expect:
        for line in open(a.expect):
            obj, wire_sha, n, obj_sha = line.rstrip("\n").split("\t")
            expect[obj] = (int(n), obj_sha)
    for row in rows:
        target = a.output / row["object"]
        if row["url"] != "-":
            wire = a.output / ("wire-" + row["object"])
            subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "300", row["url"], "-o", wire], check=True)
            if row["wire_sha256"] != "-" and sha(wire) != row["wire_sha256"]:
                raise SystemExit(f"{wire.name}: wire digest mismatch")
        else:
            wire = None
        obtain(row, wire, target, a.output)
        got = (target.stat().st_size, sha(target))
        # Pinned objects must match; derived databases depend on the local SQLite build, so they are
        # recorded on acquisition A and must match that record on acquisition B (--expect).
        pinned = row["object_sha256"] != "-" and not row["how"].startswith("caniusedb:")
        if pinned and got != (int(row["object_bytes"]), row["object_sha256"]):
            raise SystemExit(f"{target.name}: expected {row['object_bytes']} {row['object_sha256']}, got {got}")
        if expect and got != expect[row["object"]]:
            raise SystemExit(f"{target.name}: acquisition A recorded {expect[row['object']]}, got {got}")
        print(row["object"], sha(wire) if wire else "-", got[0], got[1], sep="\t", flush=True)

if __name__ == "__main__":
    main()

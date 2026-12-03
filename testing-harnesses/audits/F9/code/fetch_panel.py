#!/usr/bin/env python3
"""F9 panel: a bounded subset of the DF23 codec corpus and the DF25 yq history, fetched and checked
against the SHA-256 (GH Archive busybox.net and ftp.gnu.org are refused by this session's egress policy, so caniuse JSON
stands in for the DF23 confirm log/JSON object and ripgrep's rg binary for busybox, zlib-1.3.1.tar for grep-3.10.tar) recorded in DF23/corpus.tsv and DF25/panel.sha256, plus a seeded random control.
usage: python3 -I fetch_panel.py OUT DF23_CORPUS_TSV DF25_PANEL_SHA256"""
import csv, gzip, hashlib, io, random, subprocess, sys, zipfile
from pathlib import Path

out, tsv, panel = Path(sys.argv[1]), Path(sys.argv[2]), Path(sys.argv[3])
out.mkdir(parents=True, exist_ok=True)
WANT = ["caniuse-1.0.30001800.json", "sqlite3-3450000.c", "loghub-linux-2k.log", "loghub-apache-2k.log",
        "yq-4.44.1", "rg-14.1.0", "northwind.db", "zlib-1.3.1.tar", "bert-tiny.bin", "ripgrep-14.1.0.tar.gz"]

def sha(b): return hashlib.sha256(b).hexdigest()

def curl(url):
    return subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "900", url], stdout=subprocess.PIPE, check=True).stdout

rows = {r["object"]: r for r in csv.DictReader(tsv.open(), delimiter="\t")}
for name in WANT:
    r, dst = rows[name], out / name
    if dst.exists() and sha(dst.read_bytes()) == r["object_sha256"]:
        print("have", name); continue
    how = r["how"]
    if how.startswith("gzhead:"):
        n = int(how[7:])  # stream: only the first n decompressed bytes are needed
        p = subprocess.Popen(["curl", "-fsSL", "--retry", "3", r["url"]], stdout=subprocess.PIPE)
        with gzip.GzipFile(fileobj=p.stdout) as g:
            data = g.read(n)
        p.kill()
        data = data[: data.rfind(b"\n") + 1]
    else:
        wire = curl(r["url"])
        assert sha(wire) == r["wire_sha256"], (name, "wire")
        if how == "raw": data = wire
        elif how == "gz": data = gzip.decompress(wire)
        elif how == "xz": data = subprocess.run(["xz", "-dc"], input=wire, stdout=subprocess.PIPE, check=True).stdout
        elif how.startswith("tgz:"):
            data = subprocess.run(["tar", "-xzOf", "-", how[4:]], input=wire, stdout=subprocess.PIPE, check=True).stdout
        elif how.startswith("zip:"):
            with zipfile.ZipFile(io.BytesIO(wire)) as z: data = z.read(how[4:])
        else: raise SystemExit(how)
    assert sha(data) == r["object_sha256"], (name, "object", sha(data))
    dst.write_bytes(data); print("got", name, len(data))

# DF25 yq history (val/dev binary; part B)
pins = dict(l.split()[::-1] for l in panel.open() if l.strip())
for v in ["4.44.1", "4.44.2", "4.44.3", "4.44.5"]:
    dst = out / f"yq/yq-{v}"; dst.parent.mkdir(exist_ok=True)
    if dst.exists() and sha(dst.read_bytes()) == pins[f"yq/yq-{v}"]:
        print("have", dst.name); continue
    data = curl(f"https://github.com/mikefarah/yq/releases/download/v{v}/yq_linux_amd64")
    assert sha(data) == pins[f"yq/yq-{v}"], v
    dst.write_bytes(data); print("got", dst.name, len(data))

rnd = random.Random(9).randbytes(4 << 20)
(out / "random-4m.bin").write_bytes(rnd); print("random-4m.bin", sha(rnd))

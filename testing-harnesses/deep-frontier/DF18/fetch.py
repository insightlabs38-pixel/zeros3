#!/usr/bin/env python3
"""DF18 authentic history fixtures for the dedup-admission study.

  fetch.py OUT            fetch every row of fixtures.tsv into OUT, verify SHA-256
  fetch.py OUT --select   (once) choose versions by the rule below and write fixtures.tsv

Selection rule (pinned by fixtures.tsv afterwards):
  caniuse-json  development  caniuse-db data.json, every 2nd version 1.0.30001700..1.0.30001826
  typescript-js development  typescript lib/typescript.js, the last patch of each 4.0..5.9 minor
  grep-tar      held-out     GNU grep release tarballs 3.0..3.12 (xz decompressed)
Objects are written as OUT/<family>/<seq>-<name>; seq is the release order.
"""
import argparse, csv, hashlib, io, json, lzma, re, sys, tarfile, urllib.request
from pathlib import Path

HERE = Path(__file__).resolve().parent
TSV = HERE / "fixtures.tsv"
FIELDS = ["family", "role", "seq", "object", "url", "how", "wire_sha256", "object_bytes", "object_sha256"]


def get(url):
    with urllib.request.urlopen(url, timeout=120) as r:
        return r.read()


def extract(wire, how):
    if how == "xz":
        return lzma.decompress(wire)
    if how.startswith("tgz:"):
        with tarfile.open(fileobj=io.BytesIO(wire), mode="r:gz") as t:
            return t.extractfile(how[4:]).read()
    raise ValueError(how)


def select():
    rows = []
    meta = json.loads(get("https://registry.npmjs.org/caniuse-db"))
    for k, n in enumerate(range(1700, 1827, 2)):
        v = f"1.0.3000{n}"
        if v in meta["versions"]:
            rows.append(dict(family="caniuse-json", role="development", seq=k, object=f"caniuse-{v}.json",
                             url=meta["versions"][v]["dist"]["tarball"], how="tgz:package/data.json"))
    meta = json.loads(get("https://registry.npmjs.org/typescript"))
    best = {}
    for v in meta["versions"]:
        m = re.fullmatch(r"(\d+)\.(\d+)\.(\d+)", v)
        if m and (4, 0) <= (int(m[1]), int(m[2])) <= (5, 9):
            key = (int(m[1]), int(m[2]))
            if key not in best or int(m[3]) > int(best[key].split(".")[2]):
                best[key] = v
    for k, key in enumerate(sorted(best)):
        v = best[key]
        rows.append(dict(family="typescript-js", role="development", seq=k, object=f"typescript-{v}.js",
                         url=meta["versions"][v]["dist"]["tarball"], how="tgz:package/lib/typescript.js"))
    for k, v in enumerate(["3.0", "3.1", "3.3", "3.4", "3.5", "3.6", "3.7", "3.8", "3.10", "3.11", "3.12"]):
        rows.append(dict(family="grep-tar", role="held-out", seq=k, object=f"grep-{v}.tar",
                         url=f"https://ftp.gnu.org/gnu/grep/grep-{v}.tar.xz", how="xz"))
    return rows


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("out")
    ap.add_argument("--select", action="store_true")
    a = ap.parse_args()
    out = Path(a.out)
    if a.select:
        rows = select()
    else:
        rows = list(csv.DictReader(open(TSV), delimiter="\t"))
    for row in rows:
        dst = out / row["family"] / f"{int(row['seq']):03d}-{row['object']}"
        if dst.exists() and not a.select and hashlib.sha256(dst.read_bytes()).hexdigest() == row["object_sha256"]:
            continue
        wire = get(row["url"])
        ws = hashlib.sha256(wire).hexdigest()
        if not a.select and ws != row["wire_sha256"]:
            sys.exit(f"{row['object']}: wire sha256 {ws} != pinned {row['wire_sha256']}")
        obj = extract(wire, row["how"])
        os_ = hashlib.sha256(obj).hexdigest()
        if not a.select and os_ != row["object_sha256"]:
            sys.exit(f"{row['object']}: object sha256 mismatch")
        row.update(wire_sha256=ws, object_bytes=len(obj), object_sha256=os_)
        dst.parent.mkdir(parents=True, exist_ok=True)
        dst.write_bytes(obj)
        print(row["family"], row["seq"], row["object"], len(obj), flush=True)
    if a.select:
        with open(TSV, "w", newline="") as f:
            w = csv.DictWriter(f, FIELDS, delimiter="\t", lineterminator="\n")
            w.writeheader()
            w.writerows(rows)


if __name__ == "__main__":
    main()

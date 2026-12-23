#!/usr/bin/env python3
"""DF154 corpora (corpora.tsv; a set is committed before its fetch). usage: python3 -I fetch154.py CORPORA.tsv SET OUT [FAMILY]
npm: newest n stable versions, tarball checked against the registry's sha512. pypi: sdists checked against sha256, stored as the
decompressed tar. debsnap: the first snapshot of each day of a month, first n days, decompressed xz, checked against that
snapshot's Release file. gosrc: go release source tars, decompressed, sha256 from go.dev/dl.
Writes OUT/<family>/<NN> (01 oldest) and OUT/<family>.tsv."""
import base64, csv, fnmatch, gzip, hashlib, io, json, lzma, re, subprocess, sys, tarfile
from pathlib import Path
CUTOFF = "2026-12-20"
def curl(url):
    return subprocess.run(["curl", "-fsSL", "--retry", "5", "--retry-all-errors", "--max-time", "600", url], stdout=subprocess.PIPE, check=True).stdout
def npm(pkg, member, n):
    doc = json.loads(curl("https://registry.npmjs.org/" + pkg.replace("/", "%2f")))
    vs = sorted((v for v in doc["versions"] if "-" not in v and doc["time"].get(v, "9") < CUTOFF), key=lambda v: doc["time"][v])
    for v in reversed(vs):
        d = doc["versions"][v]["dist"]; data = curl(d["tarball"])
        assert base64.b64encode(hashlib.sha512(data).digest()).decode() == d["integrity"].split()[0][7:]
        with tarfile.open(fileobj=io.BytesIO(data)) as tf:
            if member in tf.getnames():
                yield v, tf.extractfile(member).read()
def pypi(pkg, ext, n):
    doc = json.loads(curl(f"https://pypi.org/pypi/{pkg}/json"))
    rel = sorted(((fs[0]["upload_time_iso_8601"], v, fs) for v, fs in doc["releases"].items() if fs and re.fullmatch(r"[0-9.]+", v)), reverse=True)
    for t, v, fs in rel:
        f = next((f for f in fs if fnmatch.fnmatch(f["filename"], "*" + ext)), None)
        if t < CUTOFF and f:
            data = curl(f["url"]); assert hashlib.sha256(data).hexdigest() == f["digests"]["sha256"]
            yield v, gzip.decompress(data) if ext.endswith("gz") else data
def debsnap(path, month, n):
    arch, month = ("debian/" + month).rsplit("/", 1)[-2:] if "/" in month else ("debian", month)
    y, m = month.split("-")
    page = curl(f"https://snapshot.debian.org/archive/{arch}/?year={y}&month={int(m)}").decode()
    days = {}
    for ts in re.findall(r'href="(\d{8}T\d{6}Z)/"', page):
        days.setdefault(ts[:8], ts)
    suite, rest = path.split("/", 1)
    for ts in [days[d] for d in sorted(days)][:n][::-1]:
        u = f"https://snapshot.debian.org/archive/{arch}/{ts}/dists/{suite}/"
        data = curl(u + rest); h = hashlib.sha256(data).hexdigest()
        assert f" {h} " in curl(u + "Release").decode()
        yield ts, lzma.decompress(data)
def gosrc(minor, _, n):
    for r in json.loads(curl("https://go.dev/dl/?mode=json&include=all")):
        if re.fullmatch(re.escape(minor) + r"(\.\d+)?", r["version"]):
            f = next(f for f in r["files"] if f["kind"] == "source"); data = curl("https://go.dev/dl/" + f["filename"])
            assert hashlib.sha256(data).hexdigest() == f["sha256"]
            yield r["version"], gzip.decompress(data)
def main():
    table, want, out = sys.argv[1], sys.argv[2], Path(sys.argv[3])
    for r in csv.DictReader(open(table), delimiter="\t"):
        if r["set"] != want or len(sys.argv) > 4 and r["family"] != sys.argv[4]:
            continue
        N, d, rows = int(r["n"]), out / r["family"], []
        d.mkdir(parents=True, exist_ok=True)
        for i, (v, data) in enumerate(globals()[r["source"]](r["package"], r["member"], N)):
            (d / f"{N - i:02d}").write_bytes(data)
            rows.append((r["family"], f"{N - i:02d}", v, len(data), hashlib.sha256(data).hexdigest()))
            if i + 1 == N:
                break
        with open(out / (r["family"] + ".tsv"), "w") as f:
            f.writelines("\t".join(map(str, x)) + "\n" for x in reversed(rows))
        print(r["family"], len(rows), sum(x[3] for x in rows), flush=True)
main()

#!/usr/bin/env python3
"""DF155 collections (collections.tsv): DF132's fetch132.py sources plus jars and byte ranges of numeric files.
usage: python3 -I fetch155.py FETCH132 TSV SET OUT [FAMILY...]   Bytes are data, never run."""
import csv, hashlib, re, subprocess, sys
from pathlib import Path
src = Path(sys.argv[1]).read_text(); assert src.rstrip().endswith("\nmain()")
g = {"__name__": "f132"}; exec(compile(src.rstrip()[:-len("main()")], "fetch132", "exec"), g)
def jar(pkg, pat, n):  # group:artifact, newest n plain releases
    grp, art = pkg.split(":"); base = f"https://repo1.maven.org/maven2/{grp.replace('.', '/')}/{art}"
    vs = [v for v in re.findall(r"<version>([^<]+)</version>", g["curl"](f"{base}/maven-metadata.xml").decode()) if re.fullmatch(r"[0-9.]+", v)]
    vs = sorted(vs, key=lambda v: [int(x) for x in v.split(".")], reverse=True)[:n]
    for v in reversed(vs):
        b = g["curl"](f"{base}/{v}/{art}-{v}.jar")
        assert hashlib.sha1(b).hexdigest() == g["curl"](f"{base}/{v}/{art}-{v}.jar.sha1").decode().split()[0]; yield v, [(f"{art}.jar", b)]
def rng(url, span, n):  # one file, bytes a-b; %HF is Hugging Face's resolve form
    name = url.rsplit("/", 1)[1]
    yield span, [(name, subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "600", *(["-r", span] if span != "all" else []), url], stdout=subprocess.PIPE, check=True).stdout)]
g.update(jar=jar, rng=rng)
table, want, out, only = sys.argv[2], sys.argv[3], Path(sys.argv[4]), sys.argv[5:]
for r in csv.DictReader(open(table), delimiter="\t"):
    if r["set"] != want or only and r["family"] not in only: continue
    rows, tot = [], 0
    for i, (v, files) in enumerate(g[r["source"]](r["package"], r["members"], int(r["n"])), 1):
        for name, data in files:
            if not data: continue
            assert ".." not in name; f = out / r["family"] / f"{i:02d}" / name
            f.parent.mkdir(parents=True, exist_ok=True); f.write_bytes(data); tot += len(data)
            rows.append((want, r["family"], f"{i:02d}", v, name, len(data), hashlib.sha256(data).hexdigest()))
    assert rows, r["family"]
    (out / f"{r['family']}.manifest.tsv").write_text("".join("\t".join(map(str, x)) + "\n" for x in rows))
    print(r["family"], len(rows), tot, sorted({x[3] for x in rows}), flush=True)

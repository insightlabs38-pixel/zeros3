#!/usr/bin/env python3
"""Large contents by release. usage: python3 -I fetch_large.py SET OUT. OUT/<family>/<NN>/<file>; bytes are data, never run."""
import gzip, io, json, re, subprocess, sys, tarfile
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
want, out = sys.argv[1], Path(sys.argv[2])
def get(u): return subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "90", u], stdout=subprocess.PIPE, check=True).stdout
def put(f, i, n, b):
    d = out / f / f"{i:02d}"; d.mkdir(parents=True, exist_ok=True); (d / n).write_bytes(b); print(f, i, n, len(b), sep="\t", flush=True)
def npm(p, pick, n):  # files of a package's newest plain releases
    m = json.loads(get("https://registry.npmjs.org/" + p.replace("/", "%2f")))
    vs = sorted((v for v in m["versions"] if re.fullmatch(r"\d+\.\d+\.\d+", v)), key=lambda v: [int(x) for x in v.split(".")])[-n:]
    for i, v in enumerate(vs, 1):
        with tarfile.open(fileobj=io.BytesIO(get(m["versions"][v]["dist"]["tarball"]))) as t:
            for e in t:
                if e.isreg() and re.search(pick, e.name) and e.size > 1 << 20: put(re.sub(r"\W", "_", p), i, Path(e.name).name, t.extractfile(e).read())
def tar(f, repo, tags):  # source archives, unzipped
    for i, v in enumerate(tags, 1): put(f, i, f + ".tar", gzip.decompress(get(f"https://github.com/{repo}/archive/refs/tags/{v}.tar.gz")))
sets = {
 "dev": [lambda: npm("@esbuild/linux-x64", "esbuild$", 6), lambda: npm("typescript", r"lib/typescript\.js$", 6), lambda: npm("pdfjs-dist", r"legacy/build/pdf.worker.mjs$", 6),
         lambda: npm("@swc/core-linux-x64-gnu", r"\.node$", 5),
         lambda: tar("django", "django/django", ["5.1"] + [f"5.1.{k}" for k in range(1, 6)]), lambda: tar("redis", "redis/redis", [f"7.2.{k}" for k in range(6)])],
 "hold": [lambda: npm("@biomejs/cli-linux-x64", "biome$", 5), lambda: npm("sass", r"sass\.dart\.js$", 5), lambda: npm("cesium", r"Build/Cesium/Cesium\.js$", 5),
          lambda: tar("nginx", "nginx/nginx", [f"release-1.26.{k}" for k in range(4)]), lambda: tar("git", "git/git", [f"v2.45.{k}" for k in range(4)]),
          lambda: tar("rails", "rails/rails", [f"v7.1.{k}" for k in range(4)])]}
with ThreadPoolExecutor(6) as ex:
    for f in [ex.submit(j) for j in sets[want]]:
        try: f.result()
        except Exception as e: print("FAILED", e)

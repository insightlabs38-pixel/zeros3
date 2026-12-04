#!/usr/bin/env python3
# F18 external controls (outside the engine runtime): per version-family key, delta chains with zstd --patch-from
# and xdelta3 in both orientations (forward: each version against its predecessor, oldest anchored; reverse: each
# version against its successor, newest anchored), anchors compressed alone with zstd. Every member is decoded and
# compared with the original by SHA-256. One JSONL row per (key, tool, orientation).
# usage: python3 -I controls.py CORPUS SPLIT OUT.jsonl WORKDIR [families]
import hashlib, json, os, resource, shutil, subprocess, sys, time
corpus, split, out, work = sys.argv[1:5]
fams = set(sys.argv[5].split(",")) if len(sys.argv) > 5 else None
rows = [l.rstrip("\n").split("\t") for l in open(os.path.join(corpus, f"manifest-{split}.tsv"))][1:]
keys = {}
for fam, _, kind, name, size, sha in rows:
    if kind != "V" or (fams and fam not in fams):
        continue
    keys.setdefault(fam + "/" + name.split("@")[0], []).append((os.path.join(corpus, split, fam, name), sha))
def cpu():
    r = resource.getrusage(resource.RUSAGE_CHILDREN); return r.ru_utime + r.ru_stime
def run(*a):
    subprocess.run(a, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
def sha(p):
    return hashlib.sha256(open(p, "rb").read()).hexdigest()
LVL = os.environ.get("F18_ZSTD_LEVEL", "19")
def solo(src, dst):
    run("zstd", "-q", "-f", f"-{LVL}", "--long=27", src, "-o", dst)
def unsolo(src, dst):
    run("zstd", "-q", "-f", "-d", "--long=27", src, "-o", dst)
TOOLS = {
    "zstd": (lambda base, t, o: run("zstd", "-q", "-f", f"-{LVL}", "--long=27", f"--patch-from={base}", t, "-o", o),
             lambda base, d, o: run("zstd", "-q", "-f", "-d", "--long=27", f"--patch-from={base}", d, "-o", o)),
    "xdelta3": (lambda base, t, o: run("xdelta3", "-e", "-f", "-9", "-s", base, t, o),
                lambda base, d, o: run("xdelta3", "-d", "-f", "-s", base, d, o)),
}
os.makedirs(work, exist_ok=True)
with open(out, "a") as fo:
    for key, vs in keys.items():
        n = len(vs)
        for tool, (enc, dec) in TOOLS.items():
            for orient in ("forward", "reverse"):
                total = 0; c_enc = 0.0; c_dec = 0.0; ok = True; anchor = 0
                for i, (p, want) in enumerate(vs):
                    j = i - 1 if orient == "forward" else i + 1
                    d, r = os.path.join(work, "d"), os.path.join(work, "r")
                    c0 = cpu()
                    if 0 <= j < n:
                        enc(vs[j][0], p, d)
                    else:
                        solo(p, d)
                    c1 = cpu()
                    if 0 <= j < n:
                        dec(vs[j][0], d, r)
                    else:
                        unsolo(d, r)
                    c2 = cpu()
                    sz = os.path.getsize(d); total += sz
                    if not (0 <= j < n):
                        anchor = sz
                    c_enc += c1 - c0; c_dec += c2 - c1
                    if sha(r) != want:
                        ok = False
                logical = sum(os.path.getsize(p) for p, _ in vs)
                rec = {"kind": "F18_CONTROL", "split": split, "key": key, "versions": n, "tool": tool, "orientation": orient,
                       "zstd_level": LVL, "logical": logical, "bytes": total, "anchor_bytes": anchor, "enc_cpu_s": c_enc,
                       "dec_cpu_s": c_dec, "exact": ok}
                fo.write(json.dumps(rec) + "\n"); fo.flush(); print(json.dumps(rec), flush=True)
shutil.rmtree(work, ignore_errors=True)

#!/usr/bin/env python3
"""F40 trace fetcher: real version histories from public git repositories, in commit (arrival) order.
usage: fetch40.py OUT_DIR REPO_URL [PATHSPEC ...] [--max-versions N] [--max-file-kib K] [--every K] [--partial 1]
(--partial 1: blobless clone; the blobs used are fetched lazily, one request each)
Writes OUT_DIR/manifest.tsv rows: key, version_index, commit, sha256, size, blob_path, commit_epoch
(first-parent history, oldest first; a deleted path becomes a row with size -1 and blob_path '-').
Blobs are stored once by git blob id under OUT_DIR/blobs."""
import hashlib, os, subprocess, sys

def sh(args, cwd=None, inp=None):
    return subprocess.run(args, cwd=cwd, input=inp, capture_output=True, check=True).stdout

def main():
    a = sys.argv[1:]
    opts = {"--max-versions": 0, "--max-file-kib": 512, "--every": 1, "--partial": 0}
    pos = []
    i = 0
    while i < len(a):
        if a[i] in opts:
            opts[a[i]] = int(a[i + 1]); i += 2
        else:
            pos.append(a[i]); i += 1
    out, url, specs = pos[0], pos[1], pos[2:]
    os.makedirs(out + "/blobs", exist_ok=True)
    rep = out + "/repo.git"
    if not os.path.isdir(rep):
        sh(["git", "clone", "-q", "--bare"] + (["--filter=blob:none"] if opts["--partial"] else []) + [url, rep])
    log = sh(["git", "log", "--first-parent", "--reverse", "--format=C %H %ct", "--raw", "--no-abbrev", "--no-renames", "-z", "HEAD", "--"] + specs, cwd=rep)
    # parse: "C <h> <t>\n" header then raw entries ":mode mode sha sha status\0path\0"
    rows, vi, cur = [], {}, None
    toks = log.split(b"\0")
    commits = []
    j = 0
    pending = None
    while j < len(toks):
        t = toks[j]
        if not t:
            j += 1; continue
        t = t.lstrip(b"\n")
        if t.startswith(b"C "):
            parts = t.split(b"\n", 1)
            h, ct = parts[0].split()[1:3]
            cur = [h.decode(), int(ct), []]
            commits.append(cur)
            if len(parts) > 1 and parts[1].startswith(b":"):
                t = parts[1]
            else:
                j += 1; continue
        if t.startswith(b":"):
            f = t[1:].split()
            path = toks[j + 1].decode("utf-8", "replace")
            cur[2].append((f[3].decode(), f[4].decode()[0], path))
            j += 2; continue
        j += 1
    commits = commits[::opts["--every"]] if opts["--every"] > 1 else commits
    want = []
    for h, ct, ch in commits:
        for blob, st, path in ch:
            want.append((h, ct, blob, st, path))
    # fetch blob sizes and bodies in one batch
    blobs = sorted({w[2] for w in want if w[3] != "D"})
    sizes = {}
    if blobs:
        o = sh(["git", "cat-file", "--batch-check=%(objectname) %(objectsize)"], cwd=rep, inp=("\n".join(blobs) + "\n").encode())
        for l in o.decode().splitlines():
            b, s = l.split()[:2]
            sizes[b] = int(s) if s.isdigit() else -1
    n = 0
    lim = opts["--max-versions"]
    maxb = opts["--max-file-kib"] << 10
    with open(out + "/manifest.tsv", "w") as m:
        for h, ct, blob, st, path in want:
            if lim and n >= lim:
                break
            if st == "D":
                if path in vi:
                    m.write(f"{path}\t{vi[path]}\t{h}\t-\t-1\t-\t{ct}\n"); vi[path] += 1; n += 1
                continue
            s = sizes.get(blob, -1)
            if s < 0 or s > maxb:
                continue
            p = f"{out}/blobs/{blob}"
            if not os.path.exists(p):
                b = sh(["git", "cat-file", "blob", blob], cwd=rep)
                with open(p + ".tmp", "wb") as f:
                    f.write(b)
                os.rename(p + ".tmp", p)
            b = open(p, "rb").read()
            v = vi.get(path, 0)
            m.write(f"{path}\t{v}\t{h}\t{hashlib.sha256(b).hexdigest()}\t{len(b)}\t{os.path.abspath(p)}\t{ct}\n")
            vi[path] = v + 1; n += 1
    print(out, "versions", n, "keys", len(vi), "commits", len(commits))

main()

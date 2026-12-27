#!/usr/bin/env python3
"""An independent reader of an exported release (zeros3 release export -layout), without zeros3.

relcheck.py DIR: derives each part's identities from the files alone, as section 16zj7 defines them, and compares them with
experiment.json: files (physical), an image's closure from index.json down (every blob's SHA-256 and size), a go cache's
actions and outputs. Prints one line per part and exits 1 unless all agree."""
import hashlib, json, os, sys

def sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for b in iter(lambda: f.read(1 << 20), b""):
            h.update(b)
    return h.hexdigest()

def files_of(d):
    out = []
    for root, _, names in os.walk(d):
        for n in names:
            p = os.path.join(root, n)
            if os.path.isfile(p) and not os.path.islink(p):
                out.append((os.path.relpath(p, d), os.path.getsize(p), sha(p)))
    return sorted(out)

def files_line(path, size, digest):
    return "%s\t%d\t%s\n" % (json.dumps(path), size, digest)

MANIFESTS = {"application/vnd.oci.image.index.v1+json", "application/vnd.docker.distribution.manifest.list.v2+json",
             "application/vnd.oci.image.manifest.v1+json", "application/vnd.docker.distribution.manifest.v2+json"}

def image(d):
    ix = json.load(open(os.path.join(d, "index.json")))
    seen, refs, foreign = {}, [], []
    def walk(desc):
        dg, size, mt = desc["digest"], desc["size"], desc.get("mediaType", "")
        if dg in seen:
            return
        p = os.path.join(d, "blobs", "sha256", dg.split(":", 1)[1])
        if not os.path.exists(p):
            if desc.get("urls") or "nondistributable" in mt or ".foreign." in mt:
                foreign.append(dg)
                return
            raise SystemExit("missing blob " + dg)
        if os.path.getsize(p) != size or "sha256:" + sha(p) != dg:
            raise SystemExit("damaged blob " + dg)
        body = open(p, "rb").read() if mt in MANIFESTS or mt == "" else None
        doc = json.loads(body) if body is not None else None
        if mt == "" and doc is not None:
            mt = doc.get("mediaType") or ("application/vnd.oci.image.manifest.v1+json" if "config" in doc else "application/vnd.oci.image.index.v1+json")
        seen[dg] = (size, mt)
        if doc is not None:
            for b in ([doc["config"]] if doc.get("config") else []) + doc.get("layers", []):
                walk(b)
            for m in doc.get("manifests", []):
                walk(m)
    for e in ix["manifests"]:
        walk(e)
        a = e.get("annotations") or {}
        refs.append((a.get("io.zeros3.repository", ""), a.get("org.opencontainers.image.ref.name", ""), e["digest"], seen.get(e["digest"], (0, e.get("mediaType", "")))[1]))
    lines = "".join(sorted("%s\t%d\t%s\n" % (dg, s, mt) for dg, (s, mt) in seen.items()))
    return {"blobs": len(seen), "graph": hashlib.sha256(lines.encode()).hexdigest(), "refs": sorted(refs), "foreign": sorted(foreign)}

def gocache(d):
    outs = {}
    for sub in os.listdir(d):
        if len(sub) == 2 and os.path.isdir(os.path.join(d, sub)):
            for n in os.listdir(os.path.join(d, sub)):
                if n.endswith("-d") and len(n) == 66:
                    outs[n[:64]] = os.path.join(d, sub, n)
    lines = []
    for sub in os.listdir(d):
        if len(sub) != 2 or not os.path.isdir(os.path.join(d, sub)):
            continue
        for n in os.listdir(os.path.join(d, sub)):
            if not (n.endswith("-a") and len(n) == 66 and n.startswith(sub)):
                continue
            f = open(os.path.join(d, sub, n), "rb").read().decode("latin-1")
            parts = f.split()
            if len(f) != 175 or parts[0] != "v1" or parts[1] != n[:64]:
                continue
            out, size = parts[2], int(parts[3])
            p = outs.get(out)
            if p is None or os.path.getsize(p) != size or sha(p) != out:
                raise SystemExit("action %s: output %s missing or damaged" % (n[:64], out))
            lines.append("%s\t%s\t%d\n" % (n[:64], out, size))
    return {"actions": len(lines), "entries": hashlib.sha256("".join(sorted(lines)).encode()).hexdigest()}

def main(d):
    rec = json.load(open(os.path.join(d, "experiment.json")))
    forms = json.load(open(os.path.join(d, "exported.json")))["forms"] if os.path.exists(os.path.join(d, "exported.json")) else {}
    ok = True
    for p in rec["parts"]:
        m, md = p["member"], os.path.join(d, p["member"])
        fl = files_of(md)
        physical = hashlib.sha256("".join(files_line(*f) for f in fl).encode()).hexdigest()
        res = {"files": physical == p["physical"]}
        if p.get("image"):
            got, want = image(md), p["image"]
            wrefs = sorted((r.get("repository", ""), r.get("tag", ""), r["digest"], r["media_type"]) for r in want["refs"])
            res = {"closure": got["graph"] == want["graph"] and got["blobs"] == want["blobs"], "refs": [list(r) for r in got["refs"]] == [list(r) for r in wrefs],
                   "files": res["files"] or forms.get(m) == "oci-layout"}
        if p.get("gocache"):
            got = gocache(md)
            res["actions"] = got["entries"] == p["gocache"]["entries"] and got["actions"] == p["gocache"]["actions"]
        good = all(res.values())
        ok = ok and good
        print(m, p["role"], "agrees" if good else "DIFFERS", res)
    return 0 if ok else 1

if __name__ == "__main__":
    sys.exit(main(sys.argv[1]))

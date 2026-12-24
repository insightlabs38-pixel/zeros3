#!/usr/bin/env python3
"""oci_fetch.py LAYOUT REGISTRY REPO TAG [TAG...]: pull linux/amd64 images into an OCI layout directory.

Anonymous registry v2 client (bearer challenge if asked), standard library only. Every blob is checked by
size and SHA-256 before it is kept; every gzip layer's DiffID is checked by a streaming inflate. Nothing that
is fetched is executed, unpacked to disk or interpreted beyond the JSON documents. Appends one JSON line per
image to LAYOUT/images.jsonl: repo, tag, index/manifest/config digests and the layers with their DiffIDs.
"""
import hashlib, json, os, sys, urllib.request, urllib.error, zlib

ACCEPT = ", ".join([
    "application/vnd.oci.image.index.v1+json", "application/vnd.docker.distribution.manifest.list.v2+json",
    "application/vnd.oci.image.manifest.v1+json", "application/vnd.docker.distribution.manifest.v2+json"])
MAX_BLOB = 1 << 30
tokens = {}


def req(url, accept=None, scope_repo=None):
    for attempt in range(2):
        h = {"User-Agent": "oci-fetch/1"}
        if accept:
            h["Accept"] = accept
        if scope_repo in tokens:
            h["Authorization"] = "Bearer " + tokens[scope_repo]
        try:
            return urllib.request.urlopen(urllib.request.Request(url, headers=h), timeout=120)
        except urllib.error.HTTPError as e:
            if e.code == 401 and attempt == 0 and "Bearer" in e.headers.get("WWW-Authenticate", ""):
                ch = e.headers["WWW-Authenticate"].split(" ", 1)[1]
                kv = dict(p.split("=", 1) for p in ch.split(","))
                kv = {k.strip(): v.strip().strip('"') for k, v in kv.items()}
                q = "service=%s&scope=%s" % (kv.get("service", ""), kv.get("scope", "repository:%s:pull" % scope_repo))
                with urllib.request.urlopen(kv["realm"] + "?" + q, timeout=60) as t:
                    j = json.load(t)
                tokens[scope_repo] = j.get("token") or j.get("access_token")
                continue
            raise
    raise RuntimeError("auth failed")


def blob_path(layout, dgst):
    alg, hx = dgst.split(":", 1)
    assert alg == "sha256" and len(hx) == 64 and all(c in "0123456789abcdef" for c in hx), dgst
    return os.path.join(layout, "blobs", "sha256", hx)


def keep(layout, dgst, size, data_iter):
    p = blob_path(layout, dgst)
    if os.path.exists(p) and os.path.getsize(p) == size:
        return p
    os.makedirs(os.path.dirname(p), exist_ok=True)
    h, n, tmp = hashlib.sha256(), 0, p + ".part"
    with open(tmp, "wb") as f:
        for b in data_iter:
            n += len(b)
            if n > MAX_BLOB:
                raise RuntimeError("blob too large " + dgst)
            h.update(b)
            f.write(b)
    if n != size or "sha256:" + h.hexdigest() != dgst:
        os.remove(tmp)
        raise RuntimeError("mismatch %s: %d bytes, %s" % (dgst, n, h.hexdigest()))
    os.rename(tmp, p)
    return p


def chunks(r):
    while True:
        b = r.read(1 << 20)
        if not b:
            return
        yield b


def doc(reg, repo, ref):
    with req("https://%s/v2/%s/manifests/%s" % (reg, repo, ref), ACCEPT, repo) as r:
        body = r.read(4 << 20)
        return body, r.headers.get("Content-Type", "")


def diffid(path):
    d, h = zlib.decompressobj(16 + zlib.MAX_WBITS), hashlib.sha256()
    with open(path, "rb") as f:
        for b in chunks(f):
            h.update(d.decompress(b))
    h.update(d.flush())
    return "sha256:" + h.hexdigest()


def main():
    layout, reg, repo, tags = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4:]
    os.makedirs(layout, exist_ok=True)
    with open(os.path.join(layout, "oci-layout"), "w") as f:
        f.write('{"imageLayoutVersion":"1.0.0"}')
    for tag in tags:
        body, ct = doc(reg, repo, tag)
        top = "sha256:" + hashlib.sha256(body).hexdigest()
        keep(layout, top, len(body), [body])
        j = json.loads(body)
        mdig = top
        if "manifests" in j:
            m = [x for x in j["manifests"] if x.get("platform", {}).get("os") == "linux" and x["platform"].get("architecture") == "amd64"][0]
            mb, _ = doc(reg, repo, m["digest"])
            keep(layout, m["digest"], m["size"], [mb])
            mdig, j = m["digest"], json.loads(mb)
        cfgd = j["config"]
        with req("https://%s/v2/%s/blobs/%s" % (reg, repo, cfgd["digest"]), None, repo) as r:
            cp = keep(layout, cfgd["digest"], cfgd["size"], chunks(r))
        cfg = json.load(open(cp))
        ids = cfg["rootfs"]["diff_ids"]
        layers = []
        for i, l in enumerate(j["layers"]):
            p = blob_path(layout, l["digest"])
            if not (os.path.exists(p) and os.path.getsize(p) == l["size"]):
                with req("https://%s/v2/%s/blobs/%s" % (reg, repo, l["digest"]), None, repo) as r:
                    keep(layout, l["digest"], l["size"], chunks(r))
            ok = None
            if "gzip" in l["mediaType"]:
                ok = diffid(p) == ids[i]
            layers.append({"digest": l["digest"], "size": l["size"], "mediaType": l["mediaType"], "diffid": ids[i], "diffid_ok": ok})
        rec = {"registry": reg, "repo": repo, "tag": tag, "top": top, "manifest": mdig, "config": cfgd["digest"], "layers": layers}
        with open(os.path.join(layout, "images.jsonl"), "a") as f:
            f.write(json.dumps(rec) + "\n")
        print(repo, tag, mdig[:19], [(x["digest"][7:19], x["size"], x["diffid_ok"]) for x in layers], flush=True)


if __name__ == "__main__":
    main()

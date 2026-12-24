#!/usr/bin/env python3
"""mk_layout.py LAYOUT REPO FILE...: wrap each tar.gz file as the single layer of an OCI image (in the order given),
config and manifest written here, and append the images to LAYOUT/images.jsonl as oci_fetch.py does."""
import gzip, hashlib, json, os, shutil, sys

layout, repo, files = sys.argv[1], sys.argv[2], sys.argv[3:]
os.makedirs(os.path.join(layout, "blobs", "sha256"), exist_ok=True)


def put(b):
    d = hashlib.sha256(b).hexdigest()
    with open(os.path.join(layout, "blobs", "sha256", d), "wb") as f:
        f.write(b)
    return "sha256:" + d


for fn in files:
    tag = os.path.basename(fn)[:-len(".tar.gz")]
    data = open(fn, "rb").read()
    h = hashlib.sha256()
    with gzip.open(fn, "rb") as g:
        while True:
            b = g.read(1 << 20)
            if not b:
                break
            h.update(b)
    diffid = "sha256:" + h.hexdigest()
    layer = put(data)
    cfg = json.dumps({"architecture": "amd64", "os": "linux", "rootfs": {"type": "layers", "diff_ids": [diffid]}}, sort_keys=True).encode()
    cd = put(cfg)
    man = json.dumps({"schemaVersion": 2, "mediaType": "application/vnd.oci.image.manifest.v1+json",
                      "config": {"mediaType": "application/vnd.oci.image.config.v1+json", "digest": cd, "size": len(cfg)},
                      "layers": [{"mediaType": "application/vnd.oci.image.layer.v1.tar+gzip", "digest": layer, "size": len(data)}]}, sort_keys=True).encode()
    md = put(man)
    rec = {"registry": "local", "repo": repo, "tag": tag, "top": md, "manifest": md, "config": cd,
           "layers": [{"digest": layer, "size": len(data), "mediaType": "application/vnd.oci.image.layer.v1.tar+gzip", "diffid": diffid, "diffid_ok": True}]}
    with open(os.path.join(layout, "images.jsonl"), "a") as f:
        f.write(json.dumps(rec) + "\n")
    print(repo, tag, layer[:19], len(data))

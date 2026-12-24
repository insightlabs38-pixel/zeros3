#!/usr/bin/env python3
"""tar_census.py LAYOUT: file-level census of every gzip layer in LAYOUT/images.jsonl (in order).

For each layer: members, tar bytes, body bytes; body bytes whose SHA-256 already occurred in an earlier layer
(any image, any position) and in the same image position of the previous image; header bytes. Reads blobs
with tarfile in stream mode, never extracts to disk.
"""
import gzip, hashlib, json, os, sys, tarfile

layout = sys.argv[1]
seen = {}
prev_by_pos = {}
tot = {"tar": 0, "body": 0, "new_any": 0, "members": 0, "gz": 0}
for line in open(os.path.join(layout, "images.jsonl")):
    im = json.loads(line)
    key = im["repo"] + ":" + im["tag"]
    for pos, l in enumerate(im["layers"]):
        p = os.path.join(layout, "blobs", "sha256", l["digest"][7:])
        if "gzip" not in l["mediaType"]:
            continue
        mem, body, new_any, same_prev, tarbytes = 0, 0, 0, 0, 0
        prev = prev_by_pos.get((im["repo"], pos), set())
        cur = set()
        with gzip.open(p, "rb") as g:
            tf = tarfile.open(fileobj=g, mode="r|")
            for m in tf:
                mem += 1
                if m.isfile():
                    f = tf.extractfile(m)
                    h = hashlib.sha256()
                    while True:
                        b = f.read(1 << 20)
                        if not b:
                            break
                        h.update(b)
                    d = h.hexdigest()
                    body += m.size
                    cur.add(d)
                    if d not in seen:
                        new_any += m.size
                        seen[d] = m.size
                    if d in prev:
                        same_prev += m.size
            tarbytes = g.tell() if hasattr(g, "tell") else 0
        prev_by_pos[(im["repo"], pos)] = cur
        tot["tar"] += tarbytes; tot["body"] += body; tot["new_any"] += new_any; tot["members"] += mem; tot["gz"] += l["size"]
        print("%-40s L%d gz=%9d tar=%9d members=%6d body=%9d new=%9d (%.1f%%) same_as_prev_pos=%.1f%%" % (
            key, pos, l["size"], tarbytes, mem, body, new_any, 100.0 * new_any / max(1, body), 100.0 * same_prev / max(1, body)))
print("TOTAL", tot, "new/body=%.3f" % (tot["new_any"] / max(1, tot["body"])))

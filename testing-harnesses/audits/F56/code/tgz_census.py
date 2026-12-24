#!/usr/bin/env python3
"""tgz_census.py FILE...: for tar.gz files in the order given, regular-file bytes not seen (by SHA-256) in an earlier one."""
import gzip, hashlib, os, sys, tarfile
seen = set()
for fn in sys.argv[1:]:
    body = new = n = 0
    with gzip.open(fn, "rb") as g:
        tf = tarfile.open(fileobj=g, mode="r|")
        for m in tf:
            n += 1
            if m.isfile():
                d = hashlib.sha256(tf.extractfile(m).read()).hexdigest()
                body += m.size
                if d not in seen:
                    new += m.size
                    seen.add(d)
    print("%s gz=%d members=%d body=%d new=%d (%.1f%%)" % (os.path.basename(fn), os.path.getsize(fn), n, body, new, 100.0 * new / max(1, body)))

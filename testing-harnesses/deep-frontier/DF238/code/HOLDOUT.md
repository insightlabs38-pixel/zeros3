# DF238 held-out lab: fixed before the data was fetched (2026-12-27 16:58Z)

Data (authentic, fetched once into /tmp/df238data, sha256 in raw/data.txt):
- A, wide: botocore 1.35.40-1.35.45 from PyPI: the wheel (zip, deflated, thousands of JSON files) and the sdist (tar.gz) of each.
- B, deep: CPython 3.12.6, 3.12.7, 3.12.8 source releases, as .tgz and as the same tar uncompressed (gunzip of the .tgz).

Runs (one store per row, offline Store API in a lab test with tag df238lab; medians of 3 where timed):
1. cold: one derivation of all releases at once (unpack every archive into out/), then `derive verify`.
2. warm: releases added one at a time (refresh per release), and `latest/` overwritten with the newest wheel each time.
3. shared: the same archive under two names: the second is moved, not made.
4. incumbent: the client way: GET each object, unpack on the host with the standard library, `SyncDir` into a tree.
5. closure: capture archive of the derivation series (record, inputs, output), import into an empty store, verify there.

Expectations:
- E1: a refresh with one new release costs at most 25% of the cold run's per-release time (A), because nothing else is touched.
- E2: of the overwritten `latest` wheel, at least 90% of deflated members are taken by key, not decoded.
- E3: B as uncompressed tar: written bytes (stored anew) at most 5% of the unpacked bytes; as .tgz all bytes are decoded.
- E4: every output equals an independent Python (tarfile, zipfile) extraction of the same objects (code/check.py).
- E5: derive cold is faster than the incumbent (GET, extract, sync) for B as tar, and not slower than 1.5x for A.
- E6: the restored closure verifies; the record and units files are under 2% of the output's bytes.

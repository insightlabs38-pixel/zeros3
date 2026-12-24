# DF179 held-out plan (written before any of this data was fetched; the engine is the commit that adds this file, or a later one whose change is named in the README)

Development: golang.org/x/tools and golang.org/x/net (`economy.py dev`), `instant.py` with 2 rounds.

- **A, `instant.py`, 20 rounds**: PostgreSQL, documents and a volume, written without a pause; 20 captures as a unit, 20 part by part in each order.
- **B, `economy.py held`**: documents k8s.io/client-go v0.34.1 to v0.34.2, disk prometheus v0.306.0 to v0.307.0, pgbench scale 8 with 4000 transactions between the states.

Expected:
1. A: none of 20 captures inconsistent; at least 15 of 20 of each other arm. Pause p50 under 1 ms, no more than one try.
2. B: state 1 is sent with at most 0.35 of the bytes of state 0; the disk and the documents alone with at most 0.15 of theirs.
3. B: an lzma archive of state 0 at most 0.95 of tar.xz -1, state 1 against its base at most 0.35.
4. B: restoring everything from the second store takes at most 0.5 of the time of unpacking and checking tar.xz; from lzma archives at most 1.0.
5. B: extra space while restoring at most 2% of the result. Every restored file equal, also after three kills.

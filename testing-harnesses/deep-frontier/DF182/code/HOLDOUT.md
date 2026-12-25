# DF182 held-out plan (written before the inputs were fetched)

Development used synthetic key names (lab modes scopes, hot, stores). Held out: real trees with their real names, contents and changes.

**Inputs** (release sources from the projects' own sites, one object per regular file; code/ holds no copy)
- H1 Node.js v20.10.0 to v20.15.0, six releases (nodejs.org/dist): one large scope and its parts.
- H2 Django 5.0 to 5.0.5, six releases (PyPI sdists): a middle-sized one with few changes.
- H3 Node.js v20.10.0 and v20.15.0 with every directory of depth 4 as a scope of its own (at most 2000): many scopes.

Changed before any run: the plan first named GitHub archives, and DefinitelyTyped's packages for H3. This session's GitHub access does not cover
other repositories, so those that had been downloaded were deleted unused, and these sources took their place.

**Procedure** (lab mode `real`): each release replaces the one before in one bucket (changed files are put, missing ones deleted). After each:
a snapshot of the bucket and one of every top-level directory (H3: every directory of depth 4), a mark, and a transfer of the bucket's snapshot to a second
server on loopback. After the last: random single-key lookups in an old snapshot, close, open, mark, verify, deletion of the oldest snapshots, mark.
Every snapshot is compared, key by key with ETags, with a model at the end, at the source; the transferred ones at the destination too.

**Arms** pin, candidate, pin again (A/A); three rounds, order rotated; medians. Written = bytes given to write calls.

**Expected before the run** (later generations of the bucket's snapshot, candidate against pin)
1. Written by a snapshot: at most 0.25 (H1), 0.25 (H2). 2. CPU of a snapshot: at most 0.6. 3. CPU of the mark after it: at most 0.8.
4. Bytes received by the second server for a transfer, less the chunks of new content: at most 0.3. 5. Lookup p50: at most 0.1.
6. H3: no worse than 1.1 times the pin in CPU and bytes written (its scopes are mostly below the 32 objects of a catalog).
7. PUTs: CPU within the A/A spread or 3%. 8. The first snapshot of a scope may cost up to 2.5 times the pin's CPU.

## Set 2 (written after set 1, before its inputs were fetched)

Set 1 (raw/holdout1.txt) led to one change of the engine: rows and nodes take less memory when a map is made from all rows. It also showed
that file creation costs what the file system's state makes it cost, so many small scopes are compared in pairs in one process (lab mode `pairs`).

- K1 Linux 6.6.1, 6.6.2, 6.6.3 (cdn.kernel.org), top-level directories as parts. K2 CPython 3.12.0 to 3.12.4 (python.org), the same.
- K3 the names of Linux 6.6.1, directories of depth 3 as scopes, mode `pairs`.

Expected: 1 to 5 and 7 as above for K1 and K2, except CPU of a later snapshot of K2 (some 4500 objects), at most 0.8; the first snapshot at most 2.0 times
the pin's CPU. K3: at most 1.1 times the CPU over all scopes, at most 0.5 of the bytes. Rounds: two for K1 (large), three for K2, two runs for K3.

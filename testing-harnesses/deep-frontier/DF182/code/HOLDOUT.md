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

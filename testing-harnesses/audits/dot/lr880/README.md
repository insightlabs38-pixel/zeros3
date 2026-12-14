# LR880: Bounded edit overlays for exact multipart roster order

[Four primary papers](SOURCES.md) motivate keeping range order separate
from the authoritative write path and deferring rebuilding only while
the edit set stays small. The tested design is one immutable sorted
base plus at most 32 or 128 changed distinct compound tuples. A burst
past the cap invalidates the view; the next query rebuilds once.

Reproduce with `python3 lr880/replay.py` from the audit work tree and
the six existing pinned archive inputs. Corpus members yield actual
lexical prefixes and release membership diffs; a deterministic small
fraction receives a second simulated upload ID. Request interleavings
are controlled, not claimed to be production traffic. 640 ordered
page/marker outcomes matched the independent fresh-sort reference per
arm, including duplicate key IDs, prefix and grouped cursors.

| Workload | Full same-generation rebuild | 32 edits | 128 edits |
| --- | ---: | ---: | ---: |
| curl 128 single membership edits | 128 sorts / 585,362 rows | 3 / 13,719 | 0 |
| libarchive 128 single membership edits | 128 sorts / 212,488 rows | 3 / 4,981 | 0 |
| real whole-release membership burst | 1 rebuild per corpus | same | same |
| repeated toggle of a single tuple | 128 rebuilds per corpus | 0 | 0 |

The 128-edit arm sorted another 6,057/7,396 overlay additions over
the incremental curl/libarchive scans; the 32-edit arm sorted
1,524/1,855. Stable scans did not need rebuilding in any arm. These
are work counts, not an elapsed time estimate. The result warrants a
native experiment, not a default: compare the writer lock, namespace
refresh invalidation/abort/complete paths, total resident bytes and
no-index fallback, including short cold pages and teardown.

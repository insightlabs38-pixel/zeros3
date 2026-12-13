# MA2755: sealed authority group patch composition

Applies to DF89/DF90 engine blob
`fdb3c553890488ad1c9da2f38c94a96513e60944`. The patch contains
only MA2748 append buffers, MA2749 survivor buffers, and MA2754
full all-live group guard, plus the official source stamp. Exact
zero-fuzz reapplication yields engine
`93663859f371650c7b5dee81d404e1b93e766d12`. No on-disk changes.

The owner engine froze two stores. Six alternating owner/composite
pairs each ran retention pruning, three online GC passes, reopen,
deep verify, and every retained object whole and in a checked range.
The history family seeded 288 objects (216 migrated); the untouched
libarchive release family seeded 216 members (164 migrated).

- History: all 216 survivors exact; no group copying in either
  arm; identical 73,270 final group-file bytes. Paired ratios were
  1.001 allocation, 1.005 elapsed, 0.978 CPU.
- Libarchive: all 162 survivors exact; both compacted four groups,
  copied 25,940 record bytes, and ended at five files / 43,664 bytes.
  Allocation ratio 0.959, lower in all six pairs; elapsed 0.945
  (4/6) and CPU 0.980 (3/6), not reliable speed claims.
- The 15.7 MB default-size all-live rewrite result is MA2750's
  targeted short-record trace, not a result on these object mixes.
- Focused B9 concurrency, fallback and maintenance race checks,
  producer-identity proof, and Linux amd64/arm64 builds passed.
  This does not claim the full suite.

Run with the owner source/tests, Go 1.27, official generated-source
updater, and the pinned fixture archive members listed in the
receipts. `run.sh`, fixture test, and summarizer preserve the exact
measurement definition. The initial release seed hit only three
of the required four groups and is retained; the qualification
runs use the amended reproducible seed (six actual groups).

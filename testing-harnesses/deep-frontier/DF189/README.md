# DF189: full scans and the live graph hold each root and manifest once

Contributor slot 2 to DF191, which integrates and runs the gates. Pin research/next bf6bbafe (DF184-DF187, engine 3ffafc0f). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. "Atlas" is in no branch; DF14, 21, 48, 49, 82, 104, 117, 169, 170, 182, 185 and the source were used.
**Outcome: `gc`, `verify`, `stats`, `usage` and the first mark after a restart need 0.5 to 0.9 of the peak memory (the less, the larger the store) and about 0.8 of the CPU. No format, feature, flag or command is new.**

## Where memory and time went (pin, 1M objects of 256 B, a store of 790 MB)
| | heap or peak | |
|---|---|---|
| an open store | 109 MB | namespace pages are bounded at 32 MiB, locator runs at 2.5 bytes a record: DF169's idea about pages has nothing left to win |
| the live graph of scheduled maintenance | **+168 MB for good** | 173 bytes an object, more than all the rest |
| a full scan | **peak 1.4 to 1.7 GB** | roots as text in an array; every manifest in a list, two maps, a table, and three more of the graph |
| the second mark after an open | 1.3 s of CPU, the third 0.13 s | the counts of live records per pack could not start from a rebuild |

Every manifest was looked up in the locator three times a scan, every chunk twice when a graph was built.

## What was built (zeros3.go 12a, 12b; ARCHITECTURE "Roots and reachability")
1. **A log of roots** (`rootLog`) instead of `[]reachStep`: a tag, the key front-coded against the one before, the manifest's place if it is not the next new one. About 20 bytes a root. It is read in order, twice if a scan starts again.
2. **One table of manifests** (`manifestSet`): UUID and digest once, indexed by both. It is the result's live set and the graph's table.
3. **A graph being built counts in the scan's own tables.** The map of roots per UUID is gone: a UUID's count is its manifest's, and exceptions (several UUIDs, names that are none) are kept beside it.
4. A rebuild gives its live set as a delta mark does: the graph, and what only this mark's transient roots reach. So pack counts carry on in the next mark.
5. Lookups for order and presence are batched (`bestMany`); a manifest is read at the place found; the rebuild takes the chunks outside packs from the check instead of asking again.

These are known methods (front coding, open addressing, counting). Every answer is still an exact comparison of whole digests; nothing about liveness is stored.

## Results (raw/held.md; medians, new / pin, the pin against itself in brackets; expectations in code/HOLDOUT.md, written first)
| | Rust 1.80-1.82, 215k roots | Linux 6.9-6.11, 377k roots | 1M objects (synthetic, not held out) |
|---|---|---|---|
| first mark after an open: CPU | 0.81 [1.09] | 0.74 [0.95] | 0.77 [1.01] |
| its peak memory, MB | 210 / 272 (0.77) | 272 / 395 (**0.69**) | **737 / 1534 (0.48)** |
| second mark: CPU | 0.41 [0.99] | 0.33 [1.06] | **0.10** [0.95] |
| `verify`: CPU; peak | 0.85; 0.88 | 0.80; 0.68 | 0.77; 0.62 |
| `gc`: CPU; peak | 0.87; 0.76 | 0.87; 0.63 | 0.79; 0.50 |
| `stats`, `usage`: CPU; peak | 0.80-0.82; 0.79-0.82 | 0.79-0.84; 0.63-0.67 | 0.78-0.80; 0.55-0.62 |
| the graph, MB | 10.1 / 13.0 | 17.7 / 22.9 | 131.9 / 173.0 (0.76) |

- **The live sets are equal** in all eight stores: digest over chunks with lengths, manifests, counters, issues, and every root an observer hears, in order.
- **Missed, both for Rust:** peak of the first mark 0.77 (0.75 expected), of `verify` 0.88 (0.80). In small stores the block of manifests under analysis and the collector's pace weigh more than the roots.
- Idle and change marks, opens and a store of 300 objects are unchanged within the spread. At 1M the idle mark read 1.11 [1.02]; four more alternating pairs gave 110-150 ms against 126-196.
- Ten versions of 30000 keys: first mark 0.77 of the CPU, 0.80 of the peak. 48 objects of 64 MB, all chunks: no less memory, since there the chunk table is all there is (raw/dev.md).

## Considered and not built
- **A graph kept on disk**, so that a restart needs no scan: it would let a stored observation decide what is deleted. The scan stays the proof.
- **References to pack indexes instead of digests in the graph**, as locator runs have since DF169: about 48 bytes an object less, but every repack would have to move them while others read. DF190 changes packs in this group.

## Limits
- Memory still grows with manifests and chunks: 132 bytes an object of one chunk in the graph, about 0.7 GB peak at 1M with Go's default pace. No memory limit was imposed, nothing above 1M was run.
- `repair`, `tier rebalance` and other users of `computeReachability` still get their maps of hexadecimal names on top.
- If one digest is claimed with two lengths, no graph is built, whichever came first; the pin noticed that only between persistent roots.

## For DF191
- `ReferencedManifests` and `ManifestSHA` are gone from `reachabilityResult`: use `rr.mans.has(uuid)`, `range rr.mans.all`; in tests `rr.manifestMap()` and `g.uuidMap()`. `liveGraph.uuids` is gone: `uuidCount`.
- `rr.manTbl` has no lengths. After a rebuild `rr.liveSet()` is the graph's; `rr.tbl` is valid until the next mark, as its memory is the graph's.
- A new root kind is one `roots.root(...)` in `reachabilityScanOpts`; new users of `reachStep` read names by `names()` and `second()`, valid until the cursor moves.
- Seven older test files read the old fields and were changed for that; no assertion was relaxed. `df104Graph` sorts the chunk table before comparing, since its order now comes from the scan.
- Tests: raw/tests.txt (all seven new ones together under 1 s). Planted defects: raw/defects.txt, 20, seven of them missed at first. Source map and producer stamp are those of the pin.

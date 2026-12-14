# DF93: structural diff, inspection and exact storage statistics

Baseline 9bbd2c9e (DF91_COMPLETE); contributor to DF92. Frozen code 7623d038 (zeros3.go blob 1f64b4ab). Lab:
code/zeros3_df93lab_test.go.txt (tag df93lab; labx = candidate-only oracle comparisons); code/ab.sh rotates pin,
candidate and an A/A pin copy over a signed loopback server (4 vCPU, no PMU). No STATS_SPEC.md exists in the tree.

**Cost map (pin, raw/ab1-*).** The reachability membership query behind `inspect` dominated: at 5k keys (+history,
4 snapshots) 170 ms and 48 MB per request; at 20k keys x 8 snapshots 1.26 s, 343 MB. It materialized a map of
root sets for every digest in the store, formatted a name for every root, re-read manifests snapshots share with
current roots, and reopened the pack file per manifest (31% of CPU in opens). Stats spent ~45% JSON-decoding
snapshot descriptors. buildObjectDiff took 0.08 ms on 520 chunks, describe ~1 ms.

**Changes (exact outputs unchanged).**
1. queryChunkRootMembership replaces the store-wide walk: q's digests in a digest table; each distinct
   manifest read once on <=4 workers with scratch handles; rows probed (Roaring's lesson: probe from the small
   side, never materialize the large one); a root name is formed only on a hit; counts from sorted (digest, root)
   pairs (Gupta et al.'s derivation counting, evaluated only for q), so repeats and equal names keep set
   semantics; text digests match by exact spelling. At most two walks run (reachQuerySlots); a waiting request
   leaves on cancellation. The old walk is the test oracle.
2. Snapshot root tables: DF89's memo (bound to frame and page SHA-256, re-hashed on every read) gains a
   copy-on-write (key, manifest UUID, SHA) table attached after a full decode, 64 MiB budget, carried over when
   the same bytes are decoded again. Used by the query and by stats' scan (reachOpts.snapRoots); graph marks,
   verify and gc keep the full decoder. Issues are the catalog's, exactly the full scan's.
3. Scan steps pre-sized (61 of 135 MB of a stats scan was slice regrowth). Stats reuses the scan's own record
   listing (authFiles was listed twice). Diff and inspect issue their two read-only requests together (A's error
   wins when both fail). buildObjectDiff uses one digest->sides map (B first, one pass over A).

**Confirmation (frozen binary vs pin, 3 rotated rounds, A/A pin copy within 0.92-1.09; raw/ab2-*, raw/ab3-*).**
| candidate/pin, wall (CPU, alloc) | query | inspect | stats global/prefix/key |
|---|---|---|---|
| 5k keys, 4 snapshots | 0.10 (0.18, 0.30) | 0.11 | 0.42-0.44 (0.44-0.51, 0.49) |
| 20k keys, 8 snapshots | 0.08 (0.12-0.13, 0.23) | 0.08 | 0.41-0.45 (0.42-0.52, 0.39) |
| 5k, loose layout | 0.14-0.17 (0.35, 0.34) | 0.15 | 0.70-0.76 (0.70-0.75, 0.66) |
| 2k, ZEROS3_G1_RETIRE_ALL | 0.10-0.11 (0.16-0.20, 0.28-0.30) | 0.12 | 0.83-0.87 (0.83, 0.83) |
At 20k x 8 the query is 1.25 s -> 0.10 s and 343 -> 78 MB. Diff at 5 ms RTT 12.3 -> 6.3 ms (0.51x); unshaped
1.5 -> 0.9 ms. Synthetic 200k-chunk descriptors (labx): buildObjectDiff 0.66x time, 0.5x alloc.

**Tests** (zeros3_df93_test.go): every response row vs the oracle (3 manifest encodings x 2 layouts, damaged
manifest, non-canonical text, foreign own root, churn with cancellation); memo reuse/damage/same-ID replacement/
zero budget, legacy and paged; scan and serialized stats with vs without tables (mutation-checked), authority
accounting under retire-all; concurrent diff fetch and A/B error attribution; 20k randomized diffs vs the old
builder. Frozen tree (raw/focus-*, raw/race.txt): native 224 pass/3 skip/0 fail, ZEROS3_G1_RETIRE_ALL 224/3/0,
targeted race clean. validate.sh lanes are DF92's, on the integrated tree.

**Residual frontier and negatives.** After the change a query is fresh verification I/O: one pread per distinct
manifest and re-hashing each snapshot frame; output stays linear in the object's distinct chunks. Scoped stats
cannot be cheaper than global: exclusive/shared need every outside current root and the global fields always
run. Loose stats (20k): walkFileBytes ReadDir+Lstat 28%, loose manifest reads 22%, per-chunk existence stats 7%
that re-stat files the walk listed; retire-all (3k): chunk walk 28%, authorityStorage 19% (re-loads live records,
the scan keeps summaries only; stats each component file). These are DF92 inventory seams (STATE handoff).
Not adopted: dropping computeStats' namespace copy (<0.5%); a binary descriptor wire format (diff build and
describe are ~1-2 ms at 1k chunks, low volume); bitmaps (digests are uniform 256-bit, no dense ordinal domain);
sketches (Harnik FAST'16, IBM FAST'19 give estimates with ranges; IBM's reclaimable rule ref(h,S)=ref(h,FULL) is
stats' exact in/out flag bits, already O(distinct chunks)); dot MA1770/ma2418 (<2% of stats here).

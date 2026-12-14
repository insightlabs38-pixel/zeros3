# DF93: structural diff, inspection and exact storage statistics

Baseline research/next 9bbd2c9e (DF91_COMPLETE). Contributor to DF92 (integrator). Frozen candidate 7623d038
(zeros3.go blob 1f64b4ab). Lab: code/zeros3_df93lab_test.go.txt (tag df93lab, pin-compatible ops; *labx* holds
candidate-only oracle comparisons), code/ab.sh rotates pin, candidate and an A/A pin copy; absum.py takes medians.
Loopback signed server, 4 vCPU, no PMU. No STATS_SPEC.md exists in the tree; StatsResult's comments are the contract.

**Cost map (pin, raw/ab1-*).** The reachability membership query behind `inspect` dominated: at 5k keys (+history,
4 snapshots) 170 ms and 48 MB per request; at 20k keys x 8 snapshots 1.26 s, 343 MB. It materialized a map of
root sets for every digest in the store, formatted a name for every root, re-read manifests snapshots share with
current roots, and reopened the pack file per manifest (31% of CPU in open syscalls). Stats spent ~45% in full
JSON decoding of snapshot descriptors. buildObjectDiff was 0.08 ms on 520 chunks; describe is ~1 ms.

**Changes (exact outputs unchanged).**
1. queryChunkRootMembership replaces the store-wide walk: q's digests in a digest table; each distinct
   manifest read once on <=4 workers with scratch handles; rows probed (Roaring's lesson: probe from the small
   side, never materialize the large one); a root name is formed only on a hit; counts from sorted (digest, root)
   pairs, so repeats and equal names keep set semantics; text digests match by exact spelling. Two concurrent
   walks (reachQuerySlots), a waiting request leaves on cancellation. The old walk is the test oracle.
2. Snapshot root tables: DF89's memo (bound to frame and page SHA-256, re-hashed on every read) gains a
   copy-on-write (key, manifest UUID, SHA) table attached after a full decode, 64 MiB budget, carried over when
   the same bytes are decoded again. Used by the query and by stats' scan (reachOpts.snapRoots); graph marks,
   verify and gc keep the full decoder. Issues are the catalog's, exactly the full scan's.
3. Scan steps pre-sized (61 of 135 MB of a stats scan was slice regrowth). Stats reuses the scan's own record
   listing (authFiles was listed twice). Diff and inspect issue their two read-only requests together (A's error
   wins when both fail). buildObjectDiff uses one digest->sides map (B first, one pass over A).

**Confirmation (frozen binary, raw/ab2-*; candidate/pin medians, A/A within ~5% except sub-ms ops).** See
raw/ab2-summary.txt for every op. Headline at 20k x 8 snapshots: query 0.09x wall / 0.15x CPU / 0.23x alloc,
inspect 0.09x, stats 0.42x wall / 0.39x alloc; diff at 5 ms RTT 0.51x wall. Retire-all (3k keys): query 0.10x,
stats 0.78x (raw/retire.txt). Synthetic 200k-chunk descriptors: buildObjectDiff 0.66x time, 0.5x alloc.

**Tests.** zeros3_df93_test.go: oracle equality of every response row over three manifest encodings x two
layouts with a damaged manifest, direct queries (empty, unnamed, non-canonical text, foreign own root),
concurrent churn with cancellation, memo reuse/damage/same-ID replacement/zero budget (legacy and paged), scan
and serialized-stats equality with and without tables (mutation-checked) incl. authority accounting under
retire-all, concurrent diff fetch and A/B attribution, 20k randomized diffs vs the old builder.
Focused regression on the frozen tree (raw/focus-*): native 224 pass / 3 skip / 0 fail; ZEROS3_G1_RETIRE_ALL
224 / 3 / 0. Targeted race clean (raw/race.txt). validate.sh lanes are DF92's, on the integrated tree.

**Residual frontier and negatives.** After the change a query is fresh verification I/O: one pread per distinct
manifest and re-hashing each snapshot frame; output stays linear in the object's distinct chunks. Scoped stats
cannot be cheaper than global: exclusive/shared need every outside current root and the global fields always
run. Loose stats (20k): walkFileBytes ReadDir+Lstat 28%, loose manifest reads 22%, per-chunk existence stats 7%
that re-stat files the walk listed; retire-all stats: chunk walk 28%, authorityStorage re-loads live records
(scan cache keeps summaries only) and stats each component file. Those are DF92 inventory seams (STATE handoff).
Not adopted: dropping computeStats' namespace copy (<0.5%); a binary descriptor wire format (diff build and
describe are ~1-2 ms at 1k chunks, low volume); bitmaps (digests are uniform 256-bit, no dense ordinal domain);
sketches (Harnik FAST'16, IBM FAST'19: estimates with ranges; the IBM reclaimable rule ref(h,S)=ref(h,FULL) is
exactly stats' in/out flag bits, which are already exact and O(distinct chunks)); dot MA1770/ma2418 (<2% here).

# DF92 — incremental physical inventory and dead-file discovery

Baseline 9bbd2c9e (DF91_COMPLETE), shared with DF93. Lab code/zeros3_df92lab_test.go.txt (tag df92lab; DF82 trace fixture), interleaved
A/B with an A/A arm (code/ab.sh, summ.py). Literature: LITERATURE_NOTES.md. 4 vCPU, ext4, no PMU.

**Cost map (pin).** A quiet scheduled pass on 20k authority-backed objects: 143 ms wall, 203 ms CPU. 57-62% was maintDeadFiles walking
chunks/ (17.5k shard directories, one 134-byte record piece in most of them: per pass 17.5k openat+close and 35k getdents64,
raw/strace-*), 26% the mark's lstat of each live loose chunk, the rest the DF82 graph. Shard directories are never removed: an aged
loose store held 12.7k empty ones of 30k (4 KiB each; chunks/ of the auth fixture: 148 MB allocated for 2.6 MB of files). Other walkers
(stats, verify, gc, compact, tier) are explicit and keep full walks.

**Design (zeros3.go, "DF92: physical inventory of loose chunk files").** looseInv is what the walk would list, in process memory:
digest-named files by digest when at chunkPath, by path otherwise, plus manifests/<uuid>.json by path. casPublishClaimed (the only
creator of loose chunk files) and the two manifest-file writers record each rename once the inventory is armed; a scheduled pass drains
the records, then lists the first-level shards of one DF48 rotation slice (sha[0] % markMemoRotation) and chunks/ itself (manifests/ on
slice 0), replacing those entries. Candidates are entries the live set does not hold, each re-checked exactly as before (lstat:
present, not a directory, older than T0), then pins, condemnation and the drain as before; a missing file drops its entry. So staleness
only delays: a file the inventory lacks is found within markMemoRotation scheduled passes and never deleted early; nothing is inferred
from absence. Explicit passes, the first pass of a process and a pass after the 256k-record backlog overflowed list everything; an
explicit pass reports files the inventory lacked (inventory_untracked). Completeness rests on the maintainer's exclusive writer lock
(no other process of this build creates files); out-of-band files are the rotation's job. Empty shard directories a listing sees are
removed while still empty, holding shardMu exclusively in batches of 64 (publication holds it shared from its readiness check to its
last rename, so a ready bit always means the directory exists), at most 2048 per pass, not in a pass whose mark found damage (a hand
repair may put the file back).

**Results (medians, CPU ratio cand/base; A/A cand2/cand in raw/ab-*.txt).**
| fixture | quiet wall base→cand | quiet CPU | low | reclaim | churn 20% | restart (full listing) |
|---|---|---|---|---|---|---|
| auth 20k (3 reps) | 143 → 45 ms | 0.45 | 0.44 | 0.50 | 0.66 | 0.91 |
| auth 100k (2 reps) | 560 → 224 ms | 0.58 (A/A 0.83) | 0.51 | 0.64 | 0.84 | 0.95 |
| loose 20k, aged (3 reps) | 214 → 56 ms | 0.44 | 0.40 | 0.41 | 0.64 | 0.97 |
Reclaimed counts equal the pin's on every pass. The aged fixture's 12.7k empty directories went in one pass (1.7 s; now 2048 per pass).
Inventory heap 67 B/file (7.4 MB at 112k, raw/invmem; a packed layout would save ~3.9 MB of 111 MiB: not adopted). Loose PUT p50/p99:
base 894/2257 us, cand 882/2116, A/A 894/2189 (raw/put-loose-v2.txt), same mkdirat count.

**Negative / limits.** Removing a directory as soon as an unlink emptied it made an overwrite workload recreate it (mkdir + parent
fsync on the PUT path, +5-9% p50 in raw/put-loose.txt): removal now waits for a listing. A persisted inventory would need its own
fsynced log on the loose-publication path (renames are not journaled, LFS roll-forward argument); restart is dominated by the graph
rebuild (restart ratio 0.91-0.97), so it is not built. Path-relative fstatat for the live loose checks measured within noise of
os.Stat. Directory ctime as a "changed" flag is a notification, not a proof: not used. **Remaining dominant cost** of a quiet pass is
now the mark's per-pass lstat of every live loose chunk (57% of CPU at 100k): it is the DF49 detection schedule for externally removed
or truncated loose files, and keeping its one-pass bound needs a stat per file; see IDEAS (loose pieces stay loose). **DF93 boundary.**
No shared helper: the inventory is maintenance-owned, names only, never proof of absence; exact stats keep their walk. **Integration
(DF92 + DF93 on research/df92-93-integration, tested tree 7c9f1412).** Merge conflicts only in generated blocks (source/test maps,
rgProducerSource: regenerated, producer sums unchanged). TestDF92DF93Combined: inventory vs walk, DF93 rows vs its oracle, stats
loose/manifest figures vs enumeration and descriptor identity, reopen + deep verify, both lanes. Serving workload (raw/integration-
serve.txt): pass 181-196 → 63-86 ms, process CPU -3..-14%, RSS equal, GET p50 28-32 → 30-34 us and p99 170-207 → 189-224 us (3 reps;
ranges overlap, GET path untouched by either batch). Qualification on 7c9f1412: combined affected regression native and retire-all
PASS, targeted race PASS, validate.sh fast PASS (1991 pass/292 skip), validate.sh authority PASS (retire-all 2203/282/0, native
109/11/0). Tests: zeros3_df92_test.go (walk oracle at the same capture, strays, overflow, restart, concurrency, rmdir interleaving,
lifecycle, lost records, damage).

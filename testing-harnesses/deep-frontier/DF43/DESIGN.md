# DF43 design

## 1. Base-major planning trials (optimizer CPU, allocation, transient index memory)
**Problem (Phase A).** The serving optimizer plans target by target. For an in-memory target, `memOptsPar` encodes
one trial per candidate base and locality (policy `Locality = {0, 32, 256}`), and each needs the base's anchor
index (`dwDcoreIndex`, 16-32 bytes per base byte). The shared `authIdxCache` (48 MiB) held about two 3 MB-base
indexes, while a family's targets each take the family's other versions as bases. On the DF39 workload: 380 index
gets, 250 builds of 104 distinct bases, 3.5 GB of tables, 55% of process CPU in index insertion. Belady-optimal
replacement at the same capacity still needs 267 builds, so no replacement policy fixes it.

**Mechanism (`warmVerify`, `memOptsPar`, `zeros3.go`).** DF28's `warmVerify` already ranks a block of targets
(up to 64 MiB of them) and verifies long shortlists base-major. It now also collects, for each in-memory target
whose ranking has at most `Candidates` bases, every (target, base) pair. Exactly those become its singles: only
longer rankings are shortlisted by verification. For each base of the block, once:
1. build the index privately into a recycled table (`dwDcoreTables`);
2. match every needing target at every locality (`MatchLocal`), and keep the programs in `g.preOps[(v, u, loc)]`;
3. hand the table back; no index outlives its base's matches.

The locality-0 program also supplies the estimate that the shortlist's multi-base refinement asks for (`preEst`).
`memOptsPar` takes a job's programs from `preOps` and builds no index when it has all of them. A job missing any
program uses the index cache as before. Encoding, pricing, option order and the plan cache are unchanged.

**Exactness.** A trial program is a function of (target bytes, base bytes, parameters, locality). The index built
into a recycled table is the fresh index: the table is cleared, and `TestDF43RecycledIndexEqualsFresh` covers
dirty and too-small tables. Pairs the plan cache already holds are not matched (`pairCached`, the `pairBegin` key).
`TestDF43BaseMajorTrialsExact` compares the whole graph (`df24Sig`: every option of every node, in order) with the
target-by-target control at block sizes from one target to the store, with and without the plan cache. It also
checks that every program matched ahead is taken. `TestDF43OptimizeOutcomeExact` applies both arms.

**Resource bounds.** Workers admit table bytes against `rgIndexScratchBytes` (64 MiB; one table is always
admitted). Transient index memory therefore does not grow with the core count. The recycled pool keeps at most
`planWorkers` tables. Programs held ahead reference target bytes already bounded by the warm block (as DF28's
`preEst` did). Cancellation is checked per base.

## 2. Proportional decoded-source budget
The planning graph's decoded-source cache (`authWinCache`) was created at its 160 MiB cap. That held ~140 MB of
whole sources at the peak live heap (350 MB). With the trials matched base-major, sources are re-read mostly
within one target's jobs. The graph now uses the rule `authorityMigrate` already applied to its own pass: four of
the largest in-memory live objects, within [48 MiB, 160 MiB] (`planSourceBudget`). Outputs do not depend on cache
size. Dev: the same optimize time at 48 and 160 MiB, peak RSS 0.80-0.85x.

## 3. Protected-set construction by k-way merge (remote collect, backup list)
**Before (DF38).** Each root manifest was decoded to 80-byte entries, concatenated, sorted and compacted:
2.6 s and 725 MiB allocated for three 10^6-entry roots.
**Now.** `parseRemoteRootManifest` is the DF38 validator: magic, digest, header, exact count, entry validity,
strict order. It now hands each validated entry to a callback. `decodeRemoteRootManifest` is a thin wrapper.
`remoteProtectedBuilder.decode` keeps each root's (ID, size) as one presized array, split by kind (entries are
sorted by kind first). `mergeSortedIDs` merges the runs with a heap of run heads. A repeated ID keeps the earliest
root's size, which is deterministic (the DF38 sort was unstable). `loadProtectedSet` still reads, digest-checks,
binds (repository, backup, store, inventory digest, object count) and validates every root before it returns a set.
Any failure returns no set, so the collector deletes nothing. Membership (`has`) and the backup list's physical
counts are unchanged.

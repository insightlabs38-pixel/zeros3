# F41 frozen spec (committed before any held-out or scored run)

Pin: research/next b82b981af (DF104/DF105 qualified). Candidate: `patches/f41-ordered-commit.patch`
(ordered commit endpoint `/_zeros3/v3/commit-ordered`, per-token completion table scoped to a server
epoch, ordered restore and fork loops, witness for failed preparations). Frozen knobs:
`orderedCommitBatch=64`, `orderedCommitLookahead=128`, `orderedCommitRetries=3`. No persistent format change.

## Prior art read, and what it implies here
- Rodeh (B-trees, shadowing, clones): clone = copy root + increment children refcounts; lazy refcount
  on shadowing; delete walks only exclusively owned nodes. Needs refcounted pages: ZeroS3's namespace
  pages are keyed bucket+key, so a fork at another prefix cannot share them without key aliasing.
- WAFL FlexVol/FlexClone, ZFS clone: a clone is backed by a snapshot, creation writes a few blocks,
  the clone pins its origin snapshot (destroy refused; split or promote to undo). The cheap-clone
  precedent always carries a pinned origin and a split/materialize path.
- Driscoll et al.: fat nodes O(log m) per access, path copying O(path) per update, node copying O(1)
  amortized with bounded in-degree. Per-key version chains already give partial persistence per key.
- RIFL: client id + sequence, completion record durable and atomic with the mutation, retries answered
  from it, GC by acks/leases, records migrate with objects. F41 keeps the record in memory only
  (epoch-scoped) and makes the cross-epoch case an explicit, conservative reconciliation.
- Bakhvalov perf-book ch. 2, 5, 8.3, 13.2: repeated runs, A/A noise bound, measure one level deeper
  (requests per key, CPU profile, store bytes), Amdahl: the serial commit tail bounds pipelining.

## Hypotheses (scored on held-out data only)
- H1 restore: cand/pin median wall ratio, restore-s1 phase: <= 0.25 at 5 ms, <= 0.15 at 20 ms,
  <= 1.05 at 0 ms.
- H2 fork: cand/pin median wall ratio, fork phase: <= 0.10 at 5 ms, <= 0.05 at 20 ms, <= 1.00 at 0 ms.
- H3 (gate) every `state=` digest printed by a phase is identical across pin, cand and pinAA runs of
  the same tree pair and RTT; no FAIL or panic line.
- H4 store bytes written by fork, restore-s1 and fork-via-snapshot: cand within +-3% of pin.
- H5 noise: pinAA/pin median within +-10% (5, 20 ms) and +-15% (0 ms) for the scored phases; a
  hypothesis whose margin is smaller than this bound is reported as not decided.

## Held-out data (untouched before this commit)
- HO-A: /usr/lib/python3.11 -> /usr/lib/python3.12 (authentic successive releases), all files at 0 and
  5 ms; first 600 files of the sorted walk (F41_MAXFILES=600) at 20 ms.
- HO-B: /usr/lib/python3.12 -> /usr/lib/python3.13, all files, 5 ms.
Development data used so far: synthetic only (F41_N trees; raw/dev-*.txt), plus the 30/40-key
equivalence fixtures.

## Protocol and scoring
`code/life.sh` runs `TestF41LabLifecycle` (tag f41lab) one arm at a time: same host, nothing else
timed concurrently, shaped RTT = a per-request sleep in the client transport (labelled shaped loopback,
not a network). Three rounds per (pair, RTT), arm order rotated: pin,cand,pinAA / cand,pinAA,pin /
pinAA,pin,cand. pinAA is the same pin binary run again. Score = median over rounds of per-run ratios
for the phase. Everything after the held-out runs is labelled post-freeze.

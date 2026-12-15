# F41: persistent namespace forks, shared versioned views and ordered restoration

Pin research/next b82b981af. SPEC.md (frozen in 7bcedbdfd before held-out runs): literature, hypotheses.

## Recommendation for DF121
Adopt `patches/f41-ordered-commit.patch` (applies to the pin with `git apply`; no on-disk format change):
`/_zeros3/v3/commit-ordered` carries up to 64 prepared commits the server applies in order (continue on
200/412, stop on anything else, rest "not attempted"); restore and fork prepare 128 ahead; every restore
item carries the DF100 witness. Outcome contract (RIFL-style token, in-memory completion table per
server epoch): answered; refused before sending (fall back to single commits); or unknown after a lost
reply: re-read the destination, retry singly only if unchanged since preparation, else report "commit
outcome unknown". A user-requested second restore is a new run with a new token, never a retry.
Do not adopt persistent alias forks yet: modelled only, and they need a format change (see below).

## Held-out results (measured; same host, interleaved, 3 rotated rounds, shaped loopback RTT)
Data: python stdlib 3.11->3.12 (HO-A, 1290/1210 files; 600 at 20 ms), 3.12->3.13 (HO-B). raw/score.txt
| RTT | fork cand/pin | restore cand/pin | pin fork / restore | A/A pinAA/pin |
|---|---|---|---|---|
| 0 ms | 0.272 | 0.597 | 1.36 s / 0.64 s | 0.97 / 1.04 |
| 5 ms A, B | 0.019, 0.019 | 0.072, 0.071 | 27.3 s / 8.0 s (A) | 0.98-1.00 |
| 20 ms | 0.014 | 0.055 | 50.1 s / 13.0 s | 0.99-1.00 |

H1 (restore) and H2 (fork) pass at every RTT, margins far above A/A noise (H5). H3 gate: every state
digest (keys, etags, metadata, version counts) is identical across pin, cand and pinAA for fork, restore,
rerun, fork-via-snapshot, delete/prune and reopen. H4: bytes within 0.3%. Requests/key 4.00 -> 3.02.

## Correctness evidence
code/zeros3_f41eq_test.go.txt (tag f41lab): order, witness and state equal to sequential restore/fork
for batch {1,3,32,256} x lookahead {1,8,64}; lost replies (first, alternate, twice, every, late); server
restart before the reply (extra failures only "outcome unknown", none lost or duplicated); racers.
raw/focused-regression-*.txt: focused Restore/Fork/Snapshot/Witness/Sync suites and targeted race pass
(rerun post-freeze on the frozen knobs).
Witness gap (pin bug, fixed in the patch): if the snapshot is deleted while an entry whose preparation
failed waits in the lookahead window, the pin reports a conflict instead of NoSuchSnapshot.

## Alias fork break-even (modelled, raw/model-alias-fork.txt)
Measured: a materialized fork writes 472 B metadata/key (delete+prune 515 B/key) and costs 0.32-1.15
ms/key (cand, 0-20 ms). Model: an alias/overlay fork saves (1-d) of that (d = diverged fraction) but adds
~0.3 us per read of an untouched key, so it loses after ~1,000-3,800 reads per untouched key, and it pins
origin versions overwritten while it lives. Like FlexClone/ZFS it needs a split path, alias journal
records, GC roots, prune rules and a migration fence: a DF121 format candidate for short-lived forks.

## Thin spots
- Completion table is in memory and bounded (512 runs, FIFO): after a restart or eviction a lost reply
  becomes a conservative "outcome unknown" if the destination changed, not an exact answer.
- Shaped loopback (client sleep), not a network; 128-deep concurrency untested on real servers. Fork
  gain at RTT is mostly pipelining the sequential pin fork lacks (DF88 source-timing caveat); batch vs
  lookahead were separated only on synthetic dev data (raw/dev-tune-syn-5ms.txt).
- Test client keeps 2 idle connections per host (churn in the 0 ms profile); three old fixtures were
  extended to see ordered commits (in the patch); renewals committed partial raw files mid-run.

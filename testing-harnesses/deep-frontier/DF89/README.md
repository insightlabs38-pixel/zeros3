# DF89: snapshots, version history and restoration frontier

Pin research/next 7359d680 (DF88_COMPLETE). Evidence in raw/, harnesses in code/ (lab tests are .txt behind
tag df89lab and join no root discovery; ab.sh runs pin, candidate and an A/A copy of the pin in rotated order,
absum.py takes medians). Loopback fixtures only; 4 vCPU, no PMU.

**Cost map (raw/ab-catalog.txt, pin).** At 30k keys x 12 snapshots, every scheduled reachability mark,
snapshot list and show re-read and JSON-decoded every descriptor (legacy) or re-walked every page and
re-encoded the legacy frame (paged): 0.6-1.0 s CPU and 0.4-0.9 GB allocated per mark or list, 73-88% of a
scheduled mark. Capture is 12 ms and legacy publish 50-90 ms. Paged publish costs 3-4x legacy (full rebuild,
every existing page re-read and compared), and 1% random change rewrites 58% of pages (IDEAS.md). Namespace
restore makes 4 sequential requests per key (22 ms/key at 5 ms RTT). Prune planning of 400k versions spent a
third of its CPU in memmove (row-by-row append of the result).

**1. Validated catalog memo.** A per-store memo holds, per snapshot, the SHA-256 of the exact stored frame,
its page digests, the graph fingerprint and the summary. Every read still reads the stored bytes: a hit needs
the frame to hash to the remembered digest and every page to be re-read and re-authenticated (once per scan).
Otherwise the full decoder runs, so damage, a same-ID replacement, a misnamed descriptor or a missing page
reports as before. It never becomes a missing entry or a dropped GC root (TestDF89SnapshotMemo*,
TestDF89GraphMarkUsesMemo). The memo is used by graph marks (known snapshots compared by fingerprint), list and
summary show. Full readers (bundles, restore sessions, describe) are unchanged and only seed it. Medians
(candidate/pin, A/A in brackets): scheduled mark 0.16-0.23x CPU legacy, 0.06-0.13x paged [0.89-1.15];
allocation 0.04x. HTTP list 0.03-0.13x, show 0.05-0.19x. Full scans within noise in CPU, wall +8-12%
(frame hashing), allocation -25%. Portable bytes and readSnapshotFrame semantics are unchanged.

**2. Pipelined namespace restore.** Each entry's read-only prefix (snapshot describe, destination describe,
negotiate) runs up to 8 entries ahead, while relay and commit stay one at a time in listing order. Commits carry
the precondition their entry observed, and chunks relayed earlier in the run are not sent again. To keep the
sequential contract when the snapshot is deleted mid-run (TestFB02_SnapshotSessionDeletedMidRestore), entry k
commits only after a snapshot read issued after entry k-1 finished has succeeded. Per-entry outcomes, errors,
stats, exact bytes, type, metadata, history and publication order are identical to the sequential run over
empty, resumed, partial, conflicting and snapshot-deleted runs, legacy and paged, at widths 2/8/64
(TestDF89RestorePipelineMatchesSequential). Without the delivered-chunk set or the witness rule, that test
fails. No wire change, 4.0 requests/key (+0.03-0.06 tail witness reads). Wall time (raw/ab-restore.txt):
0.51x at 5 and 20 ms RTT, 0.72-0.77x at 0 RTT, CPU equal or lower. Without the witness rule it would be 0.27x
(raw/restore-nowitness.txt); that is the measured cost of the contract. A restore rerun still archives one
duplicate version per key (ADR-POL-01, unchanged; IDEAS.md).

**3. History.** Prune planning selects first, then fills one exact-size result, and skips the per-key sort
when rows are already in seq order (they are kept in archive order). Plan at 100k versions 0.07x CPU and
0.20x allocation, one key with 20k versions 0.11x. The plan, its order, IDs and report are unchanged. Apply,
reopen, version listing and lookup were measured as unchanged; the reopen cost after large prunes is in IDEAS.md.

**Tests.** New tests are in zeros3_df89_test.go. No existing test, assertion or lane was changed. Frozen engine
7b8304d7 (zeros3.go blob ca92a9bb; source map 55/55, test map 40/40, producer identity regenerated and
verified). Targeted race (memo, restore pipeline, FB02 sessions) is clean (raw/race-df89.txt). Focused
regression (snapshot, FB02/FB11, DF48-50, DF82, bundle, restore, prune, history; raw/focus-*.log): native
clean, 862 pass. Under ZEROS3_G1_RETIRE_ALL the only failures are TestAuthorityRevertRestoresCDC and
TestAuthorityZN7ModelHistory, native-lane tests that fail the same way on the pin.

## DF89/DF90 integration (recovery integrator)

Both original sessions hit a usage cap; a recovery owner took over the expired leases (DF90 finished and
DF90_READY 7bc7a8e9, see DF90/README.md). research/df89-90-integration merges DF89 (905f682e) and DF90
(7199ebc0) on DF88 7359d680; only the source-map header and rgProducerSource conflicted (regenerated: source
map 55/55, test map 40/40, producer sums unchanged). Reviewed: DF89's catalog memo keys on the SHA-256 of stored
frame bytes, so imported snapshots (published through publishSnapshotFrame, frames unchanged by DF90) only miss
once; DF90 keeps readSnapshotFrame and portable frame bytes. zeros3_df89_90_test.go (recovered from the
transcript; access key restored from the existing sync fixture) runs full + changes-only delta import, rejected
imports, three namespace restores, reopen, history prune, two GC passes and re-export, legacy and paged, fresh and
segment-level destinations (packed + inline import), with an added deep Verify at every check.

**Qualification on frozen integrated tree f040c7f5** (zeros3.go blob fdb3c553): combined affected regression,
303 tests (DF89 focus set + DF90 set + lifecycle; raw/integration-focus-*.txt): native 296 pass / 7 skip / 0 fail,
ZEROS3_G1_RETIRE_ALL 290 / 6 / 0. `validate.sh fast` PASS (1978 pass, 292 skip, 0 fail). `validate.sh authority`
PASS (strict: retire-all 2190 pass, 282 skip, 0 fail; native 109 pass, 11 skip, 0 fail). Representative
performance: DF90 go/py13 panels on the integrated binary match the DF90 candidate (artifact and root sums
identical; raw/integration-df90-panel.txt); DF89 catalog lab allocations match DF89's candidate
(raw/integration-catalog.txt). Not run (by policy): authority-race, broad race, root, qualify.

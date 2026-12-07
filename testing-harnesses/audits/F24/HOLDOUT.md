# F24 holdout (frozen before any holdout run)

Frozen 2026-12-07 at about 13:15Z, before any holdout case was run. Every case, seed, fault point rule, oracle
and pass criterion below is fixed by this commit. Rows are added only to raw/holdout/; nothing here is edited
after the run except the "Result" section at the end, which is appended.

Engine under test: zeros3-df49 built from a43758fb (sha256 prefix 206373065211bf4a). Older readers:
zeros3-df48 (3ab035dd, 866c5d0830c8968d) and zeros3-df39 (a87a40f2, 734efc17840e5c56). Mutants are built from
the same source in a disposable detached worktree; their diffs go to patches/mutants/ and never to any branch.
Oracle: the same independent client (code/f24c) and ledger rules as the main lanes: an acknowledged operation
must be visible exactly, a refused one never, an unknown one either way; reads compare bytes, not lengths;
`verify -deep` must be clean after recovery; a refusal must be explicit (non-zero exit or 4xx/5xx with a
reason), never a silent wrong answer. "Unsafe" means a lost acknowledged write, a visible refused write, wrong
bytes, a deleted object that a registered root or a live version references, or a clean verdict over damage.

## H1 Multiple sequential recovery interruptions (local)
Base store: lanes.prep_base seed 2401 (40 ops, 24 keys). Workload cut k1 in {5, 17, 31} over the barrier set
(SIGKILL), default lazy watermark. Then the recovery open is cut at k2 and the next recovery open at k3 over
the all set, for (k2, k3) in {(1,1), (2,1), (3,2), (5,3)}; then a clean open and the full check. 12 rows.
Plus the same with ZEROS3_JOURNAL_WATERMARK=sync for k1 in {5, 31} and (k2, k3) = (2,1): 2 rows.
Pass: 0 unsafe; every open either succeeds or refuses explicitly, and a refusal is cleared by the documented
salvage path without losing an acknowledged write.

## H2 Failure after remote success, before the local commit
Commands: `remote offload` and `remote backup create` on the Domain 3 base store (seed 2402 ledger).
Fault point rule: from an uncut traced run over the set write,writev,fsync,fdatasync,renameat,renameat2, take
the first three local (non-socket) syscalls after the last socket write; SIGKILL at each. 6 rows.
Then: `remote status`, rerun the same command, `remote collect -grace 0s`, restore or recall and compare.
Pass: 0 unsafe; the rerun completes; any duplicate remote object is either reused or removed only as unreferenced.

## H3 Concurrent publication and reclaim
(a) Local: serve with `-maintenance gc -maintenance-keep-versions 1 -maintenance-interval 0`; f24c work seed
2403 (8 workers, overwrite-heavy) plus a POST /_zeros3/v1/maintenance every 100 ms plus the If-Match pinned
reader, 20 s; 3 runs (seeds 2403, 2404, 2405). Pass: reader Bad=0, check with pruning rules clean, verify -deep clean.
(b) Remote: 60 s with three concurrent loops on one store and repository: PUT plus `remote backup create`;
`remote offload` plus `remote collect -grace 0s`; `remote backup release` of the oldest unreleased backup.
Pass: every backup reported created and not released restores exactly at the end; collect never deletes an
object of a registered root; concurrent refusals are explicit.

## H4 Disk pressure plus remote failure
Store on a private 64 MiB tmpfs (private mount namespace), cold tier offloaded to a loopback backend through
code/f24net. Fill the store until 507, then `remote recall -all` under each of: 503, drop-after, truncate,
and no fault (space still exhausted). Free space, recall again, read everything back. Then the reverse: offload
with drop-after while the store is full. 5 rows. Pass: 0 unsafe; no partial pack adopted; the final recall
and reads are exact; tmp leftovers are removed by the next gc.

## H5 Older-reader refusal after recovery events
Stores produced by DF49 after: (1) a quarantined unacknowledged tail; (2) a v4 namespace checkpoint;
(3) remote management (REMOTE-MANAGED.json, offloaded packs); (4) a sealed history (DF40) store, if the DF49
build produces one under the default flags, else recorded as not applicable. For each, run DF48 and DF39:
`serve` plus a read of every ledger key, `verify`, and `gc` (dry run, then -apply where it does not refuse).
Then reopen with DF49 and run the full check. Pass: an older binary either refuses explicitly or serves
exact bytes; nothing an older binary does makes DF49 lose data or refuse afterwards.

## H6 Counterexample mutants (the harness must detect each)
M1 F24-001 versionId refusal removed from the patched build: TestObjectVersionIDQueryRefused must fail.
M2 journal frame CRC not checked on read: the Domain 1 journal byte-flip case must be flagged (open refusal
   lost, content mismatch or verify failure reported as unsafe).
M3 group commit acknowledges before the journal fsync: the strace power-loss model must show an acknowledged
   write missing from a dropped-cache image.
M4 remote collect proceeds when the registry digest does not match: the registry-garbage case must show
   deleted payload objects (unsafe).
M5 the explicit maintenance pass reuses the mark memo like a scheduled pass: the damage lane's explicit case
   must show deletions before detection.
An undetected mutant is a harness gap and is reported as a finding against the harness.

## H7 Race, fuzz and vet
`go vet` on the package; `go test -race` on the DF48/DF49 maintenance race tests and the journal watermark
tests; 60 s each of FuzzFB01JournalScan, FuzzFB01CheckpointReaders, FuzzFB01RWatermarkSlot,
FuzzFB01RDesignBRecover, FuzzDF38Registry, FuzzDF38RootManifest, FuzzDF40SealDesc, FuzzDF22Sidecar.
Pass: no failure and no new crasher.

## Verdict rule
Holdout PASS: 0 unsafe in H1 to H5, all of M1 to M5 detected, H7 clean. Otherwise each miss is reported as
a finding and the close verdict cannot be COMPLETE unless the miss is explained with evidence.

## Result (appended after the runs; the text above is unchanged)

Freeze timing: the text above says "about 13:15Z"; the freeze commit is 711cd5fd at 13:03:48Z and the first
holdout receipt is 13:09:09Z, so every holdout run followed the freeze.

| case | rows | outcome | evidence |
|---|---|---|---|
| H1 sequential recovery interruptions | 14 | 0 unsafe; every open succeeded or refused explicitly; oracle check clean (167 acked, 0 violations) | raw/holdout/h1/ |
| H2 remote success, local cut | 5 | 0 unsafe; reruns completed; collect removed only unreferenced objects. Only 5 of the planned 6 points were distinct (the traced syscall points move between runs under concurrency, see DECISIONS) | raw/holdout/h2/ |
| H3a concurrent publication and reclaim | 3 | 0 unsafe; reader Bad 0; verify -deep clean | raw/holdout/h3/ |
| H3b remote concurrent loops | 1 (+1 superseded) | concurrent refusals explicit (registry lock); the end-of-run restores first failed because the host scratch disk filled (harness); recheck after cleanup: all 19 created and unreleased backups restore exactly; a released backup refuses | raw/holdout/h3/, code/h3b_recheck.py |
| H4 disk pressure plus remote failure | 28 (+7 superseded) | 0 unsafe; recall on a full store refuses before writing ("would leave X free, under the floor") or recalls partially (64 MiB) and fully (256 MiB); no partial pack adopted; drop-after on offload handled; tmp leftovers removed by the next gc (F24-008); v1 superseded (no prune, gc freed nothing) | raw/holdout/h4/ |
| H5 older readers | 10 | 0 unsafe; DF48/DF39 refuse explicitly or serve exact bytes; DF49 reopens clean afterwards | raw/holdout/h5/ |
| H6 M1 versionId refusal removed | 1 | detected: TestObjectVersionIDQueryRefused FAIL (GET versionId served "second") | raw/holdout/h6/m1.txt |
| H6 M2 journal CRC unchecked | 9 frozen | MISSED by the frozen case: both flip offsets lie in bytes other decoders reject, so baseline and mutant refuse alike. Post-freeze sweep (labelled, not a holdout pass): 217 of 251 positions detected (CRC 4/4, payload 212/227, header 1/20) | raw/holdout/h6/m2/, F24-012 |
| H6 M3 ack before fsync | 18 | detected in 9 rows (dropped-cache images miss acknowledged writes) | raw/holdout/h6/m3/ |
| H6 M4 collect on registry digest mismatch | 5 | detected: registry-garbage and wrong-repository delete payload objects (unsafe); root-corrupt still refuses through another check | raw/holdout/h6/m4/ |
| H6 M5 explicit pass reuses the memo | 9 | detected in 8 rows (deletions before detection on the explicit lane, up to 8 passes) | raw/holdout/h6/m5/ |
| H7 vet, race, fuzz | - | vet rc 0; race 116.6 s ok; 8 fuzz targets 60 s each ok, no new crasher | raw/holdout/h7/ |

Verdict under the rule above: not a holdout PASS, because M2 was missed. The miss is explained with evidence
(the frozen positions, the sweep) and is reported as F24-012 against the harness; H1-H5 had 0 unsafe rows.

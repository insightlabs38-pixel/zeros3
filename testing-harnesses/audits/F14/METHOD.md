# F14 method

1. Read `00_CAMPAIGN_START.md` and `F14_SYNTHESIS.md` in full; claimed F14 on `audit/df-f7-f14` (`8a93d2c`) with run token, 45-minute lease and renewals at each checkpoint.
2. Read every F7-F13 README, FINDINGS, patch manifest and the relevant REPORT/ROADMAP sections; DF26 index row, DF27 README and ledger (audit dispositions), DF28 ledger; FB ADR_DELTA for prior decisions (ADR-MNT-01, ADR-INT-01).
3. Revision crosswalk from `git rev-parse <rev>:zeros3.go` at every pin (CROSSWALK.md).
4. Integration check: applied F7-002 and F8-001 to pristine `a477f50` and compared the patched function bodies with `e8e86c5` byte for byte (identical); same at `57b83ea` and `a8fc90b`. Every audit patch run through `git apply --check` forward and reverse at three heads (`code/apply_matrix.sh`).
5. Real-binary rechecks at `e8e86c5` with F8's harness (a second `zeros3 serve` as the disposable bucket, SigV4 curl, loopback only): F8-001 E1 three variants, F8-002 E2.
6. Adversarial follow-up of F8-001's invariant: removed a live pack's stub and sidecar (and, separately, every file in `tiers/cold/packs`) and ran `remote collect` (`code/x3_collect_lost_stub.sh`). Reproduced deletion of live bodies (F14-001).
7. Patch for F14-001 in a detached worktree at `e8e86c5`: unit regression test (control fails unpatched), focused remote suite, the two DF26 tmpfs tests (24 MiB tmpfs), focused `-race`, real-binary before/after, apply and test at `57b83ea` and `a8fc90b`.
8. Provisional DF28 checks: F10's regression tests (extracted from F10's patches) and DF24/DF28 plan-cache tests at `57b83ea` with a 128 MiB tmpfs; F12 tests in tree; F11 gates (`code/gates_recheck.sh`).
9. Deduplicated F7-F14 findings into MASTER_FINDINGS.tsv with root-cause clusters, then wrote decisions, queue and patch index.

Classification: real engine behaviour (X1-X3, patch runs, gate rechecks, tests at DF28) vs source inspection (function identity, F14-002, F8-003 recheck) vs carried-over audit evidence (all F9/F10/F13 measurements, which F14 did not rerun).
Environment: Go 1.27.0 linux/amd64, 4 vCPU, 15 GiB, ext4; no other audit session ran during F14. Full root suite, full `-race`, real providers, power loss and media faults NOT RUN.

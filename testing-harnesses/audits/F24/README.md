# F24: failure, recovery and resource bounds

Verdict: LIMITED. Source pin DF49 close `a43758fb` (`zeros3.go` 125c8761...), audit branch only; nothing
written to research/next or main. All four 7C domains ran with real coverage, but the exclusions below and
one holdout miss (M2) keep the close from being COMPLETE.

**Answer.** Across 850 fault rows (process kills and injected errors at every barrier in one global syscall
order, a power-loss persistence model, real ENOSPC, descriptor and memory limits, remote endpoint faults and
on-disk damage) no acknowledged write was lost, no wrong byte was served and no reachable data was deleted
(F24-014). The one serious defect is not a crash path: single-object GET/HEAD/DELETE ignore `?versionId`, so
a DELETE naming any version deletes the current object, and with history pruning it cannot be restored
(F24-001, HIGH, published at discovery). It still reproduces on research/next `75e1846b` (DF50 close).

**Findings** (FINDINGS.tsv, 14 rows). HIGH F24-001 (patch below). MEDIUM F24-002: a maintenance pass needs
about 1.32 KiB per object (1.29 GiB at 10^6); an address-space limit killed the server mid-pass, no data
lost. LOW F24-003 reserve-0 wedge, F24-004 offline gc/repack exit 0 after a failed seal, F24-005 EMFILE
reported as "manifest unavailable or corrupt", F24-006 release retry after a lost ack says "lists no
backup". INFO F24-007..014: multipart and tmp leftovers, scheduled-pass detection delay (1-8 passes), lazy
watermark needs `journal salvage` after a host restart, recovery cost to 10^6 (RECOVERY_COST.tsv), the M2
test gap, RLIMIT_AS as a poor memory bound, and the coverage result.

**Patch.** `patches/F24-001-versionid-refusal.patch` refuses those requests with 400 InvalidArgument (`null`
still names the current object). On a43758fb: vet, targeted tests, TestAuthority and validate.sh
vectors+fast PASS; mutant M1 is caught. The logic-only variant applies on 75e1846b; not built there.
INTEGRATE_CANDIDATE, pending Q1 root and both authority lanes on the integration head and a real SDK replay.

**Holdout** (frozen in HOLDOUT.md at 711cd5fd before any holdout run). H1-H5 and H7 hold; mutants M1, M3, M4
and M5 are detected; M2 (journal CRC checks removed) was missed by its frozen case and caught at 217 of 251
positions in a later sweep, so the holdout is reported as not a PASS (F24-012).

**NOT RUN.** Replication faults; real S3 SDK replay; real power loss and media; loop or device-mapper
filesystems; cgroup memory limits; Retry-After and slow-loris clients; concurrent takeover; deep-verify
prefetch cache poisoning; foreground head-of-line; cold page cache; 10^7 objects; F23 P3; full Q1 suites;
any 7D prototype. Toolchain: go.mod pins go 1.27.0, auto-downloaded at 11:33:32Z (host go1.24.7).

| File | Contents |
|---|---|
| FINDINGS.tsv / .jsonl | 14 findings with evidence paths |
| FAULT_MATRIX.tsv | 850 rows: cut, reached boundary, acknowledged set, expected/actual, resume outcome |
| RECOVERY_COST.tsv | open (clean, after kill, checkpoint missing or damaged), forced replay, verify, gc and pass cost at 10^4-10^6 objects |
| FAILURE_MODEL.md, TRANSITIONS.tsv | contract, oracle, fault classes; T01-T18 durable transitions |
| HOLDOUT.md | frozen rules and results |
| DECISIONS.md, HANDOFF.tsv, IDEAS.md | dispositions, unqualified operations, ranked fixes; F24-H01..H09; F24-I001..I014 |
| F22_F24_SYNTHESIS.md | debts, patches and handoffs across F22-F24 |
| RECONCILIATION.md, METHOD.md, REPRODUCE.md | pins and handoff mapping; method and limits; commands |
| patches/MANIFEST.md | patch, mutants, hashes, apply checks, test status |
| code/, raw/ | harness (f24c oracle, f24cut, f24net, lane scripts) and receipts |
| MANIFEST.tsv | sha256 of every file except itself and STATE.md (its lease line changes at each commit) |
| STATE.md | run state and close record |

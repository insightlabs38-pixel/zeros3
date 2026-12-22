# F47 state

Status: complete (F47_COMPLETE)
Owner token: ff1052cb05ab55f7b7e2b38a37331354
Lease: released 2026-12-22T13:25:22Z by owner token ff1052cb05ab55f7b7e2b38a37331354; renewer stopped
Branch: audit/f47-closure-aware-erasure, directory testing-harnesses/audits/F47 only. Branch base 71678f1da (audit base used by F31-F46).
Engine pin: research/next 16e2c0091e15e3f84b175f8d3c3f247f2bf6212c (DF126_COMPLETE DF127_COMPLETE, engine blob ca0edac9). PARTIALLY
qualified: on ff51aaf9 (same engine blob) validate.sh fast passed (2187 pass, 0 fail); authority exited 1 on one skip outside policy
with no failing test, corrected in test only, not rerun. Chosen over acf2bf82 (F46's pin, fast failed 1) as the latest closed published
research/next; DF126 changed loose-pack maintenance (pack lifecycle), not parity or repair. Focused baseline sanity checks go to raw/.
Predecessor: F46_COMPLETE close 3943a7839, lease released 2026-12-22T10:34:53Z, renewer stopped, only testing-harnesses/audits/F46/
changed over 71678f1da, author/committer insightlabs38-pixel, no trailers; verified 2026-12-22T10:37Z.
Results 13:30Z: all work done (README). Held-out trials (raw/ho/trials-ho-*.jsonl.gz, 875 rows), post-hoc arms
(trials-posthoc-*, 375 rows, labelled not frozen), held-out lifecycle (life-ho.jsonl), placement (placement-ho-*),
regression receipts (raw/tests: fold and pin focused suites, retire-all lane, -race on TestF47). An earlier ho-zlib
run without its lab remote served (all arms 0/5, harness fault) was discarded and rerun with code/bench.py serve_remote.
Patches: patches/0001 engine (section 16j), 0002 tests; apply with git am on research/next 16e2c009.

## Remaining obligations
None. Renewer stopped and lease released 2026-12-22T13:25:22Z; results commit a32f9f6d2; this is the F47_COMPLETE commit.

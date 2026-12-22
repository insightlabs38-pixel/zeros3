# F47 state

Status: active
Owner token: ff1052cb05ab55f7b7e2b38a37331354
Lease: expires 2026-12-22T12:58:06Z (renewed every <=45 min)
Branch: audit/f47-closure-aware-erasure, directory testing-harnesses/audits/F47 only. Branch base 71678f1da (audit base used by F31-F46).
Engine pin: research/next 16e2c0091e15e3f84b175f8d3c3f247f2bf6212c (DF126_COMPLETE DF127_COMPLETE, engine blob ca0edac9). PARTIALLY
qualified: on ff51aaf9 (same engine blob) validate.sh fast passed (2187 pass, 0 fail); authority exited 1 on one skip outside policy
with no failing test, corrected in test only, not rerun. Chosen over acf2bf82 (F46's pin, fast failed 1) as the latest closed published
research/next; DF126 changed loose-pack maintenance (pack lifecycle), not parity or repair. Focused baseline sanity checks go to raw/.
Predecessor: F46_COMPLETE close 3943a7839, lease released 2026-12-22T10:34:53Z, renewer stopped, only testing-harnesses/audits/F46/
changed over 71678f1da, author/committer insightlabs38-pixel, no trailers; verified 2026-12-22T10:37Z.
Checkpoint 11:45Z: candidate folded as zeros3.go section 16j (patches/01 engine, 02 tests; git format-patch on the pin,
local commits 8da4ffaa6/b3bc1ad73 in a disposable worktree). FROZEN.md fixed the held-out plan at 11:24Z (commit 40027a47b)
before any held-out build. Dev receipts in raw/dev; held-out stores built (raw/ho/map-ho.jsonl); held-out trials running
(code/run_ho.sh: prep + run_dev_trials.sh per store, seeds 201-205), then lifecycle (code/build_life.sh pattern with the
fold lab binary) and placement (code/placement.py) on held-out, then regression suites on the folded engine.

## Remaining obligations
- Protection/closure map on real histories; current parity geometry, guarantees, equal-contract baselines.
- Native protection candidate(s) with measured publication, repair, restart; discriminating negatives.
- Dependency-aware placement/repair model with correlated domains; decision matrix.
- Patches + focused tests, README/IDEAS/raw, close with F47_COMPLETE.

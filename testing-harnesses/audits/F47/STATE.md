# F47 state

Status: active
Owner token: ff1052cb05ab55f7b7e2b38a37331354
Lease: expires 2026-12-22T11:37:49Z (renewed every <=45 min)
Branch: audit/f47-closure-aware-erasure, directory testing-harnesses/audits/F47 only. Branch base 71678f1da (audit base used by F31-F46).
Engine pin: research/next 16e2c0091e15e3f84b175f8d3c3f247f2bf6212c (DF126_COMPLETE DF127_COMPLETE, engine blob ca0edac9). PARTIALLY
qualified: on ff51aaf9 (same engine blob) validate.sh fast passed (2187 pass, 0 fail); authority exited 1 on one skip outside policy
with no failing test, corrected in test only, not rerun. Chosen over acf2bf82 (F46's pin, fast failed 1) as the latest closed published
research/next; DF126 changed loose-pack maintenance (pack lifecycle), not parity or repair. Focused baseline sanity checks go to raw/.
Predecessor: F46_COMPLETE close 3943a7839, lease released 2026-12-22T10:34:53Z, renewer stopped, only testing-harnesses/audits/F46/
changed over 71678f1da, author/committer insightlabs38-pixel, no trailers; verified 2026-12-22T10:37Z.
Checkpoint 11:20Z: dev closure map done (raw/map/map-dev.jsonl: lua, luadb, luaauth, syndev SYNTHETIC, git tags).
Native candidate WIP in code/*.wip (pack protection sets ZSPS1: per-pack RS(k,m) columns, 64 KiB slice digests,
local or domain placement, verified reseating, maintenance hook); 6 focused TestF47 tests pass on the candidate.
Next: measure candidate vs ZSPAR1 / copy+peer repair on dev stores, placement model, then freeze and held-out.

## Remaining obligations
- Protection/closure map on real histories; current parity geometry, guarantees, equal-contract baselines.
- Native protection candidate(s) with measured publication, repair, restart; discriminating negatives.
- Dependency-aware placement/repair model with correlated domains; decision matrix.
- Patches + focused tests, README/IDEAS/raw, close with F47_COMPLETE.

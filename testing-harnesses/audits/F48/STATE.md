# F48 state

Status: active
Owner token: 3d4fba52e1fab3bafe9444f57e0413c6
Lease: expires 2026-12-22T15:09:16Z (renewed 2026-12-22T14:09:16Z, renewed every <=45 min)
Branch: audit/f48-fenced-publication-recovery, directory testing-harnesses/audits/F48 only. Branch base 71678f1da (audit base used by F31-F47).
Engine pin: research/next 7d140c33f3d0730ef793a643df4e27230477e9d1 (DF128-DF131 COMPLETE and integrated, engine blob ed6336f9). PARTIALLY
qualified: on a4ea67b8 (same engine blob) validate.sh fast passed (2214 pass, 0 fail); authority exited 1 (2 failing tests, 2 skips
outside policy), corrected in tests only, engine unchanged, gate not rerun. Latest closed published research/next; chosen over F47's
16e2c009 because DF130 changed the pack format (packroot1) that portable generations and peer transfer carry.
Predecessor: F47_COMPLETE close 8522ac9ae, lease released 2026-12-22T13:25:22Z, renewer stopped, author/committer insightlabs38-pixel;
verified on the remote 2026-12-22T13:28:57Z.
Checkpoint: dev cost map of generation shipping (raw/dev/ship-dev.jsonl, code/ship.py, lab code/zeros3_f48lab_test.go.txt);
fenced-offload defect found (raw/probe) and fixed (patches/0001-0002, raw/tests). Next: local store handoff seam (seal/adopt) on cand branch f48-cand.

## Remaining obligations
- Contract and cost map of single-writer, backup, snapshot replica, planned handoff, read-only copy, federation, consensus.
- Native seam (typed transfer/root receipt, staged install, generation identity, read replica) with tests and independent oracle.
- Interruption/restart/unavailable-participant scenarios; measured restore and publication vs F37/DF119/120/121 paths.
- Alternatives (partitioned writers, fork/merge, metadata agreement) with bounded model only if needed; roadmap and falsifiers.
- README/IDEAS/raw/patches, close with F48_COMPLETE.

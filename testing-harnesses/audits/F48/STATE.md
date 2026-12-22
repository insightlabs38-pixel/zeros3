# F48 state

Status: complete (F48_COMPLETE)
Owner token: 3d4fba52e1fab3bafe9444f57e0413c6
Lease: released 2026-12-22T14:42:07Z by owner token 3d4fba52e1fab3bafe9444f57e0413c6; renewer stopped
Branch: audit/f48-fenced-publication-recovery, directory testing-harnesses/audits/F48 only. Branch base 71678f1da (audit base used by F31-F47).
Engine pin: research/next 7d140c33f3d0730ef793a643df4e27230477e9d1 (DF128-DF131 COMPLETE and integrated, engine blob ed6336f9). PARTIALLY
qualified: on a4ea67b8 (same engine blob) validate.sh fast passed (2214 pass, 0 fail); authority exited 1 (2 failing tests, 2 skips
outside policy), corrected in tests only, engine unchanged, gate not rerun. Chosen as the latest closed published research/next; DF130
changed the pack format (packroot1) that handoff images and bundles carry.
Predecessor: F47_COMPLETE close 8522ac9ae, lease released 2026-12-22T13:25:22Z, author/committer insightlabs38-pixel; verified 13:30Z.
Candidate: patches/0001-0005, git am on 7d140c33 (checked: applies cleanly, engine blob 74171fe1). Local branch f48-cand2 in a disposable
worktree; not pushed anywhere. Held-out benches ran the candidate binary before 0003's error-print tweak and 0005 (generated sections only).
Results: README.md (verdict, tables), raw/ho/score.txt (H1 H2 H4 H5 pass, H3 fails as frozen on the synthetic store), raw/tests (focused
normal and retire-all lanes, race on TestF48, concurrent adopt), raw/model.txt, raw/dev (cost map, dev handoff, negative repair barrier).

## Remaining obligations
None. Renewer stopped and lease released 2026-12-22T14:42:07Z; results commit 03a155f1; this is the F48_COMPLETE commit.
Roadmap items are not held work:
(R-3 durable batch receipts, bulk manifest repair, online import, pre-copy seal) are
see README.

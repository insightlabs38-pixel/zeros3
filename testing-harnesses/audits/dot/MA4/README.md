# MA4: locator publication, pack scrub, and ordinal merge

**Status: ACTIVE.** These are experiments pending qualification, not integration recommendations.

- Source: Q1 tested `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`; close `07639e8`. DF32 is currently active. Duet F18 is independent optimizer work, not a locator rewrite. DF14 ordinal generations are opt-in and DF21 runs are default.
- Covered as source inspection: `zeros3.go:6131–8113`, plus streaming cursors (MA3), native pack verification, ordinal generation writer, and pack usage caller. Current experimental lanes: default streaming scan and merge scratch, open-time pack rebind accounting, physical scrub scratch, and opt-in ordinal spill merging. Separately review initial cursor errors before making a merge or scan decision.
- The persistence boundary is unchanged in all performance variants: original digests, CRCs, ordering and publication checks stay. No engine code on this branch is modified. Proposed patches are separate and have not been measured or accepted at this checkpoint.
- Candidate harness exercises native reads of actual sealed packs, persisted-run scan/merge, a warm rebind, raw and compressed physical scrub, and compact ordinal merge across 2, 8 and 32 input spills. It includes exact comparisons for the merge outputs. See `code/run.sh` and `patches/`.

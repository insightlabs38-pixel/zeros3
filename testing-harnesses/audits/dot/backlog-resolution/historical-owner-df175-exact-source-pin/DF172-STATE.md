# DF172 state

- Status: DF172_READY. Contributor slot 1 of group DF172/DF173/DF174/DF175. DF175 integrates, qualifies and publishes.
- Owner token: df172-186205c74eb9. Lease RELEASED 2026-12-24T17:25:14Z; renewal stopped.
- Baseline pin: research/next 11517b73b3262c0389ad43c0fe8b746cecb58ae1 (DF168_COMPLETE DF169_COMPLETE DF170_COMPLETE DF171_COMPLETE
  DF168_DF169_DF170_DF171_INTEGRATED, all leases released), engine blob 2a7608a9575728e0673302e294c4d5ef7aaf299a.
- Predecessor slot DF168: READY a14b2b0b, lease released, merged in the pin. No recovery was needed.
- Candidate: commit 59b0f18651648522037499b76c4575bb6544df33; zeros3.go 1f8a02b7b0cb4b7dc7669af56874b28ada55d5c2,
  zeros3_df172_test.go ab3a60a9f6409dfd9fd9f996eb26afa495b38ad2. The commit after it holds only this file.
- Evidence: raw/tests.txt, raw/heldout.txt and the planted defects are of engine 7c6c301387f372b8f1e23a7c8cf3aa7294ae0779 (frozen at fcae43e9, before the held-out data);
  the candidate differs from it in one word of a comment. raw/dev.txt names earlier engines.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Source map lines and producer stamp are stale until DF175 regenerates them.
- Taken: section 16ze, command `dataset`, compose version 2 (`cut_at_ranges`), ablation `nopagecut`, testdata/df172. No store format, store feature or route.
- Remaining obligations: none.

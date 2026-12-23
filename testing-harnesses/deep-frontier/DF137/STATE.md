# DF137 state

- Status: ACTIVE. Contributor slot 2 of group DF136/DF137/DF138/DF139; DF139 integrates, qualifies and publishes.
- Owner token: df137-d55d08a6f247. Lease renewed 2026-12-23T00:25:12Z, expires 2026-12-23T03:25:12Z.
- Baseline pin: research/next 6a8f18084021014b79f5b379c56c77554baa746e (DF132_COMPLETE DF133_COMPLETE DF134_COMPLETE DF135_COMPLETE
  DF132_DF133_DF134_DF135_INTEGRATED, all four leases released), engine blob 09f279f0. No recovery needed (DF133 complete).
- Reserved here: pack codecs 12 (reference page), 13 (reference context), 14 (relative record), store feature packref2 (11 is DF139's).
- Held-out set code/held.tsv: fixed on 2026-12-22 before any tuning, not fetched. DF132's three sets are development data.
- Checkpoint 1: codecs 12-14 (multiscale selection, 64 KiB static pages, shared phrase-sequence context) in the engine; DF132 and DF137 tests pass.
- Checkpoint 2: online maintenance rewrites sealed packs together that repeat one another (pack sketches, repeatGroup), priced like raw packs.
- Suites (code/suite.sh, suite2.sh, both modes) ran; a nil-coder crash they found is fixed; six preset fixtures use noPackRefs.
- Freeze: commit 281989f2c, engine blob b7bf6098f, before the held-out set was fetched. Race and fuzz clean.
- Suites on the freeze: 2 failures, both load-dependent and on the baseline too (raw/suites.txt).
- Held-out set 1 found a defect (records of a few bytes failed publication validation and the pass repeated); fixed and tested. Set 1 is development data now.
- Held-out set 2: code/held2.tsv, fixed before its fetch.
- Freeze 2: commit 3e4f9e11c, engine blob 134950ee7, before set 2 was fetched.
- Freeze 2: suites clean but one load-dependent heap bound; held-out set 2 done (store, reads, lifecycle).
- Remaining: release-history control, report.

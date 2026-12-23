# DF141 state

- Status: DF141_READY. Lease released 2026-12-23T02:47:26Z (owner token df141-ea878357ba2f). Contributor slot 2; DF143 integrates, qualifies and publishes.
- Baseline pin: research/next 8c8941471b643db3f833a6246fb3f0795041c396, engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c.
- Candidate: commit 78895d4821c7729c48df2f7601cfd9f42652804d; zeros3.go blob f3fd4d2b874fd346bde8ffaa840606853c37b895
  (sha256 908f714a848e7df32dcdd765f923394b31f10803d05f368b523329b1d581ba62), zeros3_df141_test.go blob 8657f6710f04cd490c9e26ff1ce6bab9431324fa. Later commits change only this directory.
- Evidence: raw/tests.txt (normal, retire-all, race, fuzz on the candidate), raw/trials.jsonl, raw/geometry_*.md, raw/life*.jsonl, raw/foreground.jsonl,
  raw/encode_ab_f47.jsonl, raw/encode_profile.txt. The trials and cost runs used engine blob f3fd4d2b as well (encode A/B: 5821c699f, same encoder).
- Not run here (DF143 alone): validate.sh lanes, combined selection, TestDF45 producer tests.
- Remaining for DF143: source map row for section 16j, rgProducerSource and rgProducerSums on the combined tree.
- No open work in this assignment. Ideas outside it: IDEAS.md.

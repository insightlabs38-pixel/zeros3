# DF74 state

- Owner token: 619e9b65aed33772034216d15250e9c8
- Baseline: research/next 7f46a23d99a45afe261c205eeb7067023cfeaf32 (DF71_COMPLETE DF72_COMPLETE DF71_DF72_INTEGRATED)
- Lease: active until 2026-12-11T09:45Z (UTC)
- Checkpoint: new decoder in zeros3.go section 4b (DF19 decoder kept in zeros3_df74_df19ref_test.go for differential tests); agrees on 59k real records incl. held-out families; fuzz running. Producer identity not yet regenerated.
- Remaining: fuzz, encoder sweep, end-to-end GET A/B, race on ownership, producer identity, README/IDEAS, DF74_READY.

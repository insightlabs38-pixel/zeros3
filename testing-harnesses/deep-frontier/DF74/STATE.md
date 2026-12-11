# DF74 state

- Owner token: 619e9b65aed33772034216d15250e9c8
- Baseline: research/next 7f46a23d99a45afe261c205eeb7067023cfeaf32 (DF71_COMPLETE DF72_COMPLETE DF71_DF72_INTEGRATED)
- Status: DF74_READY. Candidate a365a933f8d35c8e9fc94218061f0fc93787066c on research/df74.
- Lease: released 2026-12-11 (UTC); integration by the DF73 owner on research/df73-74-integration.
- Change: zeros3.go section 4b only (inflate tables, fast loop, small-output scratch); no format, codec, encoder or acceptance change.
- Integration notes: the trial merge with research/df73 87ee6074 conflicts only in the source map and rgProducerSums; regenerate
  with srcmap.py and ZEROS3_PRODUCER_UPDATE=1 TestDF45ProducerIdentity (raw/merge-trial.txt). New env-gated DF74 tests are
  registered in testing-harnesses/z4/t1/skip-policy.tsv. zeros3_df74_df19ref_test.go is the old decoder kept as a test reference.
- Unfinished obligations: none. Ideas in IDEAS.md.

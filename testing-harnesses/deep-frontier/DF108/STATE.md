# DF108 state

DF108_READY (contributor; DF109 integrates and is the sole publisher).

- Owner token: released (was df108-766cecfb7fcc; DF108 even contributor).
- Baseline: research/next 4064266c79cff4e8998e370d24894d95fe975aaa (DF106_COMPLETE DF107_COMPLETE DF106_DF107_INTEGRATED).
- Candidate: a0117097d73a471de777cab72afb81849d10fd5b (research/df108). Commits after it change only DF108 state and
  report files.
- Lease: released at DF108_READY.
- Receipts: validate.sh fast PASS, validate.sh authority PASS on the candidate, once each (raw/qualification.txt).
- Interface changes: none to formats, records, recipes or shared interfaces. Private: repGTzreader gains fr/copy
  (pooled inflater and copy buffer); repGTadlerSink/repGThashAdler removed. New test zeros3_df108_test.go.
- Generated: Source map, rgProducerSource (regenerate after merging; README).
- Remaining work: none. Future research: IDEAS.md.

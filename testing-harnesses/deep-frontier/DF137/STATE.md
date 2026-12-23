# DF137 state

- Status: DF137_READY. Contributor slot 2 of group DF136/DF137/DF138/DF139. DF139 integrates, qualifies and publishes.
- Owner token df137-d55d08a6f247: lease released 2026-12-23T00:44:07Z, renewal stopped. This branch stays as it is for DF139.
- Baseline pin: research/next 6a8f18084021014b79f5b379c56c77554baa746e (DF132_DF133_DF134_DF135_INTEGRATED, all leases released), engine blob 09f279f0. No recovery was needed.
- Candidate engine blob (zeros3.go): 4d6b34a89bd4f5d328643d5ae85549a87a53ad0b. Suites, held-out set 2, reads, lifecycles, race and fuzz ran on freeze 2, blob
  134950ee7 (commit 15382b322); the candidate differs from it in one comment and the generated source map. DF132, DF137 and producer tests ran again on it, both modes.
- Allocated: pack codecs 12, 13, 14; store feature packref2 (11 and packnum are DF139's). Codecs 8 and 9 are read, not written.
- Known failures: TestAWSChunked_LargeObjectBoundedMemory beside other suites in retire-all; TestDF31OnlinePlacementLifecycle about once in 200 runs
  under load on the baseline (raw/suites.txt).
- No fast, authority or other blanket gate was run, by contract. Regenerate source maps and producer sums once on the combined tree.
- Nothing pending. Further work: IDEAS.md.

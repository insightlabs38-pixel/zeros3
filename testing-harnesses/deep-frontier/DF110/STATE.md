# DF110 state

DF110_COMPLETE DF111_COMPLETE DF110_DF111_INTEGRATED (DF110_READY e5b271ab4; integrated and published by DF111, tested
ee9a1a71b: fast and authority PASS, testing-harnesses/deep-frontier/DF111/raw/qualification.txt).

- Owner token: released (was df110-3d21c0a1be2b; DF110 even contributor).
- Baseline: research/next a3312015460ea99e451a681aafd875b38edab760 (DF108_COMPLETE DF109_COMPLETE DF108_DF109_INTEGRATED).
- Candidate: 7f0625f63b6a4cf07978603ec64db37f68d984c2 (research/df110). Commits after it change only DF110 state and
  report files.
- Lease: released at DF110_READY.
- Receipts: validate.sh fast PASS, validate.sh authority PASS on the candidate, once each (raw/qualification.txt).
- Interface changes (README "Interfaces and compatibility"): no persistent format change. packPriceLen and the pack
  writer retry Huffman-only DEFLATE for every record kind (DEX/CLR included); OptimizeReport.ZN7; plan-cache kind Z;
  rgReplayCost entry (read-tab key changes once); Store.authZN7InfoFor. New tests zeros3_df110_test.go.
- Generated: Source map, rgProducerSource (regenerate after merging; README).
- Remaining work: none. Future research: IDEAS.md.

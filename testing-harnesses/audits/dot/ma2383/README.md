# MA2383: age cached segment price using the generation the mark saw

Conditional on a confirmed MA2381 stale-price result. If the original segment sequence and size still match, reuse its prior quiet price only when both the mark's starting journal sequence and its already-captured outside-journal event counter match. Do not label a cached price with a generation sampled after the mark. Tests include ordinary expiry, expiry immediately after the mark under a native seam, and a quiet unchanged case that must not reprice. No change to average space savings, scanner proofs, persistence, or rent formula. Pending.

## Result

All three controlled lanes passed. Stock still held 12,884 B as its cached gain and did not reclaim until restart. Both generation-aware lanes reclaimed 357,300 reported file bytes without restart, including snapshot removal after the mark (reclaimed only after the next correct mark). The unchanged quiet control did not rerun the sampler. Exact survivor verification passed. MA2390 ports the fix without the experiment toggle or counters, and tests the existing DF85 rent, idle, and merge behavior alongside it.

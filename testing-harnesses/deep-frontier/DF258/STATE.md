# DF258 state

- Status: **DF258_ACTIVE**. Contributor slot 3 of DF256-DF259; DF259 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df258-b9eb4361d978. Lease claimed 2027-01-01T19:42:29Z, expires 2027-01-01T23:42:29Z.
- Baseline pin: research/next f8d58d95c803363251259869a1a9f7b46f3cb175 (DF252_COMPLETE DF253_COMPLETE DF254_COMPLETE DF255_COMPLETE
  DF252_DF253_DF254_DF255_INTEGRATED, all leases released), engine blob 462a6a2a.
  Gates there (DF255 raw/gate.txt): fast PASS 343 s; authority PASS 1399 s in full, after a first run that failed one test (TestDF228Partition, repaired there).
- Predecessor slot DF254: DF254_READY e7adf96b, released, integrated in the pin. No recovery needed.

## Selected scope (section 16zz20; 16zz18 and 16zz19 are left for DF256 and DF257)
1. Statistics of one generation: a bounded sample of its leaves, kept as rows that an expression is tried on; facts of a leaf (states, least, greatest) by the leaf's digest.
2. Physical choice: all, ranges of keys, leaves that can match, index; each field taken with the scan or after the last join; joins by hash (either side), by key or index.
3. Order of joins over connected sets, under three guesses of sizes (low, likely, high), the least regret; a join by key that gets too many rows goes on by hash.
4. Prices learned from what runs measure; explain with estimates beside actual counts; budgets of memory and rows.

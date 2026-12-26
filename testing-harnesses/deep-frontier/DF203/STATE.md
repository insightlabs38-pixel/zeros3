# DF203 state

- Status: ACTIVE. Integrator and publisher of DF200-DF203.
- Owner token: df203-d5023be5059a. Lease until 2026-12-26T08:32:57Z.
- Baseline pin: research/next 6bd62120a22fe0c636871e68e6c891da6e4f0436 (DF196_COMPLETE DF197_COMPLETE DF198_COMPLETE DF199_COMPLETE
  DF196_DF197_DF198_DF199_INTEGRATED, all leases released), engine blob 70e64a20b2d40d1ffc9bbb1d9b13b62156fa763e.
- Predecessor slot DF199: COMPLETE, released, published at the pin. No recovery needed.
- **Scope: S3 lifecycle configuration, carried out by the store itself** (engine section 16zy, store feature `objectlifecycle`, route
  `/_zeros3/v1/lifecycle`, command `lifecycle`). Put/Get/DeleteBucketLifecycleConfiguration: expiration of objects (days, date), of
  noncurrent versions (days, newer), expired delete markers, incomplete uploads; filters by prefix and size; a plan that says what
  would go before it does; `x-amz-expiration`.
- Baseline (cost map): since DF196 clients see versions, but "Nothing expires by itself": a client lists every version and deletes by ID, or
  one count for all buckets (`-maintenance-keep-versions`) and one prefix of uploads (`-maintenance-abort-multipart-*`) are set by flags.
- Invariants: only what a rule covers at S3's instant (next UTC midnight) goes; a write that comes between plan and commit wins; receipts,
  closed scopes and fenced owners are left alone; every change is an ordinary frame; stores without rules are byte for byte as before.
- Compared, not taken: a prefix as of a time (near DF201's restore), tar streams into trees (one more import), suspended versioning (needs "null" IDs).
- Seams for the group: the bucket record (type 1) and the checkpoint's bucket row get one more field.
- Own part: DONE. Merged, each READY on the common pin with its lease released: DF202 03f9ec7e, DF201 5efcb304, DF200 e106a28c. Group tests, map, stamp and costs: done.
- Now: the commit that has this line is the frozen candidate. `scripts/validate.sh fast` once, then `scripts/validate.sh authority` once (logs in /tmp/zeros3-validate), then report, publication to research/next, lease release.

# MA5032: qualified wide retirement-membership pass

**Verdict:** EFFECTIVE for the exact isolated wide selection work with
native lifecycle qualification. No whole-pass or request latency claim.
The small/narrow path stays stock; the default eight-source cap normally
does not enter this optimization.

- A clean standalone patch scans the current immutable pack descriptors
  once for membership when there are at least 4,096 descriptors and
  32 still-registered carry entries. It keeps the stock loop below that
  threshold or after enough retirements are canceled. Same pack and
  retirement locks, exact type/tier/ID matches and same swapped flags.
- In the justified [isolated screen](../ma5024/README.md), 4,096 × 32
  took 410→142 µs, and 65,536 × 256 took 109.15→2.48 ms. The set adds
  scratch allocation and loses on smaller sets. These are initially
  shared-prefix synthetic IDs; the [full-digest holdout](../ma5036/PLAN.md)
  explicitly checks that limitation before any broader timing claim.
- An actual ext4 owner built 4,160 packs. During logical retirement
  all 64 selected files remained available to an old locator and its
  reader; only after release did the next pass unlink all 64 without
  replacement writes. A reopen deep-verified 4,096 survivors and 241
  signed sampled bodies; the deleted object returned signed Not Found.
- That lifecycle was exact normal and race. Five focused groups per
  lane included 24 existing crash cuts and corruption/small-reader
  coverage. Two focused retire-all tests, both Linux builds and
  byte-identical forward/inverse receipts are preserved.
- No layout, storage floor, reader/pin, fsync, publication or unlink
  order changes. Upstream branches remain read-only.

Reproduce with `bash ma5032/run.sh` and validate independently with
`bash run-tools/accept-maintenance-remote-patch.sh ma5032` on the pinned
DF123/124 owner. Exact source, receipt and patch paths are bound locally.

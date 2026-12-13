# Which pack writers can reach these audit thresholds?

For an ordinary **non-holding CDC direct upload**, the pinned engine
publishes as soon as logical bytes plus record headers reach 64 MiB.
Every offered chunk except the final one is at least 16 KiB. De-duplication
can only reduce the number of staged rows. Before the last accepted row,
the pack is still below the target; thus its high-water row count is at
most `ceil(64 MiB / (16 KiB + record header bytes))`: **4,086 V1 or 4,093 V2**.
A short final chunk cannot produce an additional row after the publisher
has flushed. See the [checked calculation](recovery-pack-audit/standard-cdc-limit.txt).

- **MA2810's 8,192-row builder guard** is unreachable for that regular
  upload geometry. It can matter to dense maintenance/import/programmatic
  writers with other record or pack boundaries. The [combined patch](ma2818/README.md)
  remains useful for those builders and the separate active-segment path;
  its dense benchmark is not a normal PUT speedup.
- **MA2817's 4,096-row publication guard** likewise misses ordinary
  uploads with this geometry, even if adaptive compression is enabled.
  The held whole-stream authority installation bypasses the size-triggered
  flush and would need an independent reachability and effect test. Normal
  maintenance's `publishPack` passes a nil builder hash and does not enter
  that experiment either. Already-verified encoded records have their own
  existing body-proof lane. Further work needs an observed eligible
  lifecycle, not another synthetic dense threshold sweep.
- **MA2814's footer reservation** has no row-count gate and covers the
  separate small-object segment sealer. The allocation amount depends on
  whether its index allocation would otherwise grow for the footer; the
  specific 44% result is the 65,536-row test, not a universal percentage.

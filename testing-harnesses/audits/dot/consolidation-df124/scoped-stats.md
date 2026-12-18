# Store statistics without unused namespace copies

All scopes enumerate and validate current namespace rows without building a throwaway list. Retained-history totals scan the persisted representation for counts and logical sizes instead of building history entries and a second result slice. Mutable or frozen entries use their existing values. Every row is still validated, including rows outside the requested scope; uncertain raw rows are sent through the original decoder to preserve the exact error and damage behavior. No format, journal, counters, or statistics fields changed.

On the reopened fixture of 1,025 current objects and 6,144 retained versions, measured whole-store allocation fell from 15.98 MB to 13.80 MB per call. Bucket/prefix/key/absent scopes fell from about 17.13–17.16 MB to 13.83–13.86 MB. Wall-clock results varied, although the absent scope beat both controls in all three main brackets. Copy-removal alone without the raw totals parser was not selected: it cut some allocation but did not resolve the scoped timing regressions.

The stock/raw oracle compared every result for whole, bucket, prefix, exact key and absent bucket on the same committed generation. It also ran the existing multipart/empty-bucket/reopen checks. The legacy-inline and packed UUID keeper test compares encoded sums against the full decoder, including legacy archived-at times and a defensive truncated value check.

12 focused ordinary and 12 race tests passed, without skips. Two focused strict retire-all-mode tests passed. Five actual CLI JSON outputs matched byte-for-byte. Both Linux builds, producer/source-map checks and an independent exact 23-part replay passed.

[Reproduction and receipts](scoped-stats-reproduction/README.md)

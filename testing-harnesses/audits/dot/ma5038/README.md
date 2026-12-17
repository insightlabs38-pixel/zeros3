# MA5038: preserve unlink order while sorting only ready entries

**Verdict:** ready-only ordering qualified for retirement correctness;
the preparation-only performance evidence is separate from actual
filesystem synchronization and maintenance CPU.

- One pristine DF123/124 stamp. Read readiness under the same retire
  mutex; sort only entries already swapped. Avoid concatenating
  standard prefix-free tier/ID keys. The generic prefix fallback
  retains exact original order even for future prefix-related names.
- [MA5026](../ma5026/README.md) measured the extracted preparation:
  at 4,096 all-ready keys, 6.88→1.08 ms and 8.59→0.42 MB combined;
  252 exact controls per lane. Not a whole-GC throughput result.
- The real ext4 failure fixture preserved prefix accounting: one
  ordered unlink reclaimed 7 bytes before the next remove failed.
  The later and unswapped paths were still present. Retry unlinked
  the remaining two ready files and reclaimed 24 bytes, leaving
  the unswapped entry intact. All 121 comparator pairs also matched.
- Five focused ordinary and race groups, including descriptor-cache,
  old readers and 24 existing crash cuts in each lane, plus two
  retire-all controls, both Linux builds and independent exact
  forward/inverse checks. No lock, fd-eviction, on-disk or sync change.

Reproduce: `bash ma5038/run.sh` on the pinned owner, then
`bash run-tools/accept-maintenance-remote-patch.sh ma5038`.
See [MA5042](../ma5042/PLAN.md) for a separate buffer-only experiment,
not additional changes in this patch.

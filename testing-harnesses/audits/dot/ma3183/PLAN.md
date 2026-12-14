# MA3183 · Guard the 12 MiB background delta cache

Actual curl and libarchive read paths used fewer checked raw reads
and allocated less at 12 MiB, including two simultaneous libarchive
readers. The measured two-reader payload rose from 16.77 to 25.17 MB:
the tradeoff is real. Try a separate bounded patch for full background
authority deltas at least 16 MiB. Only two active contexts per store can
get four extra MiB each; excess readers and every foreground or range
reader stay at the original cap. It is an active-context payload budget,
not a global RSS cap. No extra cache, persistent ledger or serving fill.

Require actual reopened archive bodies, early close and replacement
lease behavior, three simultaneous open delta contexts, original
foreground cap, exact signed foreground range while both boosted
readers are still live, and original output SHA for all whole reads.
Use existing regressions, race, both Linux builds and exact reapply
before preserving a standalone patch. Do not stack or deploy it.

# LR98: cost of parallel SHA-256 witness scanning at scale

MA160 sizes exact worker scratch to real journal spans, without
changing the on-disk independent block width or proof. Look at
recent primary work on storage integrity verification, parallel
hash input and warm/cold scan throughput. Test warm physical files
for per-open worker caps, fixed buffer tradeoffs and concurrent
throughput (local single and multiple independently read journals).
Distinguish CPU hashing from kernel reads and peak workspace.
No new digest algorithm or persisted block width. No verification
suppression or positive cross-open cache. Keep sealed state reuse
and terminal frame checks exact. If cheap controls don't transfer
to representative files, preserve the negative timings.

# MA1554: preserve the whole-bundle request reduction without new gaps

Native follow-up to [MA1553](../MA1553/RESULT.md). Only full-object
reads can group different local stubs for the same immutable
remote object. Normalize existing gaps inside each original member,
align to existing cache pages, and merge only the union of those
pages, with no new cross-member gaps. If that full group does not
fit the existing prefetch budget, keep the original path.

Three paired signed loopback trials, all 48 returned bodies exact.
Whole reads used 15/17/16 GETs versus 35/35/35, still exactly
18,999,988 B in every run. Range-only controls took the original
16 member jobs and fetched 6,593,590 B unchanged. Total loopback
time was mixed; the reproducible advantage is fewer remote
operations, not established throughput. This experiment is not
the standalone production qualification.

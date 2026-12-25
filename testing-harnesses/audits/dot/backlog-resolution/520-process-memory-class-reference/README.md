# 520: independent diagnostic

Unit520 F31-I2 actual isolated process-local standard Go metric diagnostic PASS. Four balanced paired 16MiB reads of same real native source corpus: heap-copy median RSS/anonymous16,834,560B, heap objects16,777,264B, file RSS0; read-only map median RSS16,797,696B, anonymous20,480B, file RSS16,777,216B, heap objects0. Equivalent total RSS can reflect substantially different Go heap pressure. Own corpus mapping/unmapping, no induced host-wide pressure, actual cgroup file absent. This is process-local observable-class evidence, not cgroup PSI or page reclaimability qualification. Preserve current governor policy; future real cross-kernel/cgroup/procmem validation needed.

130 independently qualified/81 published; no native production change.

# LR863 — measured service matters more than pack-byte rank for scrub

Read the complete publisher PDFs' methods and evaluation sections:
[HATS, FAST 2026](https://www.usenix.org/system/files/fast26-ren.pdf),
[SlowSight, FAST 2027 prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-zhao.pdf),
and [Advancing Data Integrity in Linux, FAST 2026](https://www.usenix.org/system/files/fast26-gupta.pdf).
HATS uses measured interference to control background work, not a fixed byte
rank. SlowSight uses multiple signals to distinguish persistent degradation
from demand; neither result directly transfers to a single S3 origin. FS-PI
underscores that movement and proof coverage are distinct; OS health or pack
size cannot substitute for ZeroS3's end-to-end proof.

ZeroS3 currently assigns a stable inventory prefix under the byte limit, then
workers claim the next pack. An offline independent-worker model holds exact
prefix, every verification job and aggregate assigned bytes fixed. Compare
FIFO, size-first within a 2×worker window, and global size-first for six
service profiles, three worker counts and 48 seeds (864 pairs per policy).
The fixture is synthetic. It assumes independent parallel service and does
not model connection sharing, CPU contention or wire reads.

At four workers, global size-first finishes 20% earlier for large packs
concentrated at the end, but the typical small job finishes 2.52× later.
The bounded window improves the same favorable lane 4.3% while delaying
small jobs 8.4%. It fails to clear FIFO under decode-cost inversion and
unobserved slow service (worst 1.11× and 1.22× makespan). Across all seeds,
these tradeoffs do not justify a byte-order default or a new persistent
ledger. Keep FIFO. Measure request, byte and codec service on the already
queued signed MA3147 test before considering any scheduler modification.

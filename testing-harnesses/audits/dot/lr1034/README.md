# LR1034: authenticate the relevant storage subdivision, not a query abstraction

Primary readings:

- Dann, Tagliavini, Alonso, [Oasis, PVLDB 20(3), 2026](https://www.vldb.org/pvldb/vol20/p941-dann.pdf),
  §§2–4, 6 and Figs. 3, 14–15: hardware decode can overlap scan work,
  but the unit here is a database column-chunk stream. It does not
  remove ZeroS3's full CAS verification or establish HTTP tail latency.
- Pace et al., [Lance structural encodings](https://arxiv.org/pdf/2504.15247),
  §§2–4: separate strategy for narrow values (miniblock) and wide
  values (full zip), with direct lookup tied to the encoding.
  [Lance file specification](https://lance.org/format/file/) also
  distinguishes a disk page from ranges the encoding may select.
- Prammer et al., [Functional Decomposition](https://www.vldb.org/cidrdb/papers/2025/p19-prammer.pdf),
  §§1, 3–4: optimizers of predicate skipping need not share the
  compression partition. Here quote neither effect sizes nor file-format recommendations.
- [Apache Arrow late materialization, 2025](https://arrow.apache.org/blog/2025/12/11/parquet-late-materialization-deep-dive/):
  neighbor coalescing and access order matter in late materialization;
  that is separate from the unit verified by backing storage.

Replayed the 48 exact original LR1024 Arrow extents on eight fixtures
under a deterministic, hypothetical decoded-leaf LRU. The entire
object is modeled as aligned independently verified leaves; this is
**not** the current structured representation, no compression or
pack extent geometry is modeled, and a leaf miss is not a syscall.

For 64 KiB cache and plain two-ended projections, 4 KiB vs 64 KiB
leaves cut modeled query bytes 1,889,517 → 172,032 across eight
fixtures, while misses rose 30 → 42. Arrow pre-buffering then raised
4 KiB query demand to 180,224 (42 → 44 misses) but lowered 64 KiB
demand to 1,430,765 (30 → 23 misses). With 512 KiB cache either
pre-buffer setting produced the same queries' leaf demand here.
Different granularity, access order, and retention can independently
reverse the value of coalescing. No I/O or wall-time claim.

The current opaque payload getter verifies the entire component,
even for clipped header-only reads. MA4270 first isolates the
avoidable copy without changing that auth unit. A future authenticated
chunk-descriptor path needs exact signed bytes, per-request and
full-read digest policy parity, then verified calls, packed data and
metadata cost, mixed cache pressure, and actual ext4 receipts.
Do not promote fixed chunks from this model or hardware throughput
from Oasis. Keep metadata-side decisions separate from payload-side.

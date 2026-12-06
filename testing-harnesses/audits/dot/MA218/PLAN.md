# MA218 active: try segment-granularity disk reclaim in native ZeroS3

Closed DF45, cumulative MA216 selected (hex in STATE). Advance LR82
from offline real traces to the native remote cache. Keep MA217 grouped
tags out so slot alignment and victim granularity are independent.
Divide one immutable object's disposable inline CRC cache into files
of 64, 256 or 512 slots. Reconcile allocations at the unchanged cap,
keep the exact global page-index CRC and full object identity (original
name plus delimited layout/group identity), preserve old names as
separate evictable files. Baseline whole file has unchanged semantics.

Native loopback: six input objects (Go engine, independently compiled
ELF, system SQLite ELF, generated text/mixed/raw), normal pack offload,
transactional reopen and 348 byte-checked range reads per case. Compare
old and scoped reclaim under 4 and 12 MiB. Do not infer cost solely
from page faults; log actual GETs, transferred bytes, writes, evictions
and post-run physical footprint. Real remote path untested.

Separate historic LR82 playback: exact access order, immutable
replacement bytes, actual c.get/put and extents, 4 active descriptors,
forward/warm/reversed restart. Requirements include explicit semantic
identity across cache generations, short/torn slot miss + precise refill,
size cap and no alias. Assess only conditional utility if writes/requests
regress any case. Never add format variants to selected chain from one
generated policy shape.

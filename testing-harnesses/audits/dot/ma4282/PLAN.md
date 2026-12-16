# MA4282: measure scoped explicit layouts through the signed Parquet path

MA4266 improves direct parser allocation calls. Measure how much survives
actual signed HTTP, parsed root/object caches off and warm, with an isolated
parser companion. Use both wide hash-pinned DuckDB fixtures, independent
length/offset mixes for metadata, selected typed data and wide projections,
concurrency 1/8, and exact whole-file placebo. Keep mode switches outside
in-flight requests; no change to stock/candidate input identities or
authentication. Parsers on cache hit and miss share the same frozen root.

Pair adjacent arms, alternate order, report allocations, thread/process
CPU, latency and source activity separately. Preserve regressions and
whole controls rather than reporting isolated gains as service latency.
Exact normal/race replay on the prequalified one-stamp MA4266 artifact,
with test-only mode selector; no new production patch.

Control correction: both exact unranged HTTP GETs used zero typed
representation reads in the first native attempt. Keep these as
signed **whole service** placebos; do not require a typed hit for
unranged GET. The partial-range panels still require typed reads,
log the implementation counter, and assert exact output.

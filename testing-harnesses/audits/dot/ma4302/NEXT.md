# Conditional follow-up: LIST metadata reads, not reordering XML

The incumbent reads each uncached manifest through the verified
record path; it releases pack handles before emitting response data.
The existing pack-run reader already verifies **physically contiguous**
records and authenticates each payload. It does not accept gaps.
Therefore use zero-gap placement results first. A positive 4 KiB-gap
model alone is not authorization to widen the read contract.

If dense and representative mixed pages show a meaningful zero-gap
opportunity, prototype a bounded look-ahead batch using immutable
pack snapshots, with a stock fallback for missing, alternate-layout,
bad-copy, or decoder errors. Place parsed timestamps back in their
original namespace-result slots, do not retain borrowed pack bytes,
and emit no XML before all selected manifests verify. Preserve cache
hit/non-fill behavior and close before success or error writes.
Keep exact signed lexical order, pagination and stale-snapshot tests.
Measure real read calls and bytes, acquisition count, worker heap and
concurrent foreground tail, not merely fewer predicted runs.

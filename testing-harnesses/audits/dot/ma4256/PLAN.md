# MA4256: quantify the bounded padding reserve against the actual direct baseline

MA4244's ordinary direct-parser allocation counts fall
28,738→10,211 and 31,619→13,095. Use the exact qualified producer
only after normal/race and cross-build gates finish. Benchmark
the existing direct parser versus the same parser with padding
reserve on the same immutable member table, not a reserialized or
already cached parsed representation. Rotate paired order and fix
Go heap settings. Report per-parse total allocation bytes,
allocations, process CPU and elapsed medians independently.
Record exact explicit level/value padding distributions and exact
parsed equality. No HTTP, disk, or service-latency claim. Leave
packed-lazy and header arenas separate until a new profile merits
their complexity.

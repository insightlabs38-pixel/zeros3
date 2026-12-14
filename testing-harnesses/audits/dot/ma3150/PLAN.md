# MA3150 — make capped parallel scrub diagnostics reproducible
Owner engine `f116e8feb7e5f94ae39034b7d017d6f2b774aee7`. Audit only.
Scrub counts all anomalies but saves the first 256 callbacks, then sorts that
subset. Parallel reads therefore select diagnostics by completion order, not
report order. A deterministic sorted prefix would make capped reports comparable
across worker settings and local or remote completion orders. It must not make
an incomplete report eligible for targeted repair or change what is verified.

1. Define the existing pack/offset/kind order as canonical, with ordinal and detail
   only breaking ties. Retain the smallest 256 globally using a max heap.
   Prepare descriptions only for admitted events. Healthy scans allocate no heap.
2. Independently collect all events through the original verifier in test only,
   sort them, and compare the exact prefix and total to each native variant.
   The unmodified owner scrub runs in the same test binary for coverage and
   observed subset membership, without asserting a scheduler race.
   Exercise a split/resume, all-good packs, truncation and reordered event
   delivery. Run the existing repair and verification groups under race.
3. Report only reproducibility. An unlimited scan, cap size, cursor, assigned
   bytes, detection and repair eligibility stay unchanged. Any throughput
   claim requires a separate healthy/mixed native test and same-arm controls.

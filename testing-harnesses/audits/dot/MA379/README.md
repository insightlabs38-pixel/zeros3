# MA379: Exact paged bundle retries without two portable frame copies

The paged retry already has a portable descriptor from either the full or delta bundle. Reconstruct and verify the entire stored page tree as before, then compute the exact canonical frame's independent SHA-256 and compare its full header, JSON payload and CRC to the incoming bytes inside the canonical proof writer. Only an exact match reuses the descriptor. A valid but different paged descriptor is still a collision; a tree/portable proof mismatch remains a corruption error. If the encoder changes its write shape, fall back to the ordinary exact materialized comparison. No equivalence is inferred from a truncated hash, recorded index metadata alone or a prior operation.

On 32,768 native entries over two paired runs, cumulative allocations fell 140.21→131.68 MB. Elapsed medians 158.73→134.51 ms are host-local and include a noisy baseline. The clean candidate passes actual fresh import and repeated import in paged stores, durable-tree equality, valid different paged descriptor refusal, and corrupt portable identity refusal. Flat retry, earlier MA378 proof-only readers/visits, affected native tests, exact byte output, targeted race, static build/vet and reconstruction remain clean.

Apply selected.patch after MA378. Native test and ablation are separate; the clean engine contains no experiment toggle.

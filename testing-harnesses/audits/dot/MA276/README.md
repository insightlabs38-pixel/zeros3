# MA276 complete: shorten the exact four-byte Gear hash dependency chain

**EFFECTIVE in native CDC scanning; identical frozen boundaries.** Preserve the same Gear table, masks, prefix, ordered first-hit check, input end, and full returned state. In each four-byte group, fold the first two byte contributions into one unsigned polynomial term. Compute the final hash directly from the previous group's state and the weighted byte terms; do not serialize the next step through intermediate hit-test states. This is ordinary modulo-2⁶⁴ arithmetic in pure Go, not a new chunker or SIMD requirement.

| Exact paired scanner median across size/mask cells | Candidate | A/A |
|---|---:|---:|
| Seeded random | .757× | 1.001× |
| Zero-fill | .749× | .997× |
| Engine source slices | .750× | 1.006× |
| Repeating structured | .758× | .994× |

Compare compound cutoff index and returned 64-bit state in 100,000 randomized exact cases across families, normal masks, zero, wide mask and endpoints; aggregate timing signatures also agree. Lab variants: moving all four hit tests behind one aggregate flag didn't win; combining that with reassociation was slower, so only the compact exact arithmetic change is selected. Wider groups are separately assessed in MA277.

Focused native CDC and streaming matrix, race, standalone build/vet and unchanged DF45 producer identity qualify this exact source. These are local scanner CPU results on the tested host, not ingest throughput, dedup ratio, wire or storage gains. No format, version, SHA, mask or dedup changes.

# LR17: exact digest order without the memory cliff

**PROMISING under a memory budget; no engine default selected.** Nine full studies informed the comparison. Both the native guarded-sort patch and the spooled research implementation keep complete 32-byte digests, recorded lengths, and lexicographic order. The native import parser keeps its stock sort.

| Question | Observed answer |
|---|---|
| Can in-place order improve by itself? | At 1,048,576 descriptors, adaptive radix was 57–67% faster than stock on four input shapes, including unique, mixed, and phase-changing input. Both had identical 37.75 MB copy allocations; sort-only controls showed zero extra heap. |
| Is an ordinal array cheaper? | Indirect sorting made 4-byte moves but still dereferenced the full keys and added 4.19 MB at 1M rows. Unique sort was 47% slower in the no-clone control. Do not mistake less data moved per swap for less memory traffic. |
| Does a pure in-memory window transfer? | At 1M strongly repeated rows this saved 95% allocation, but mostly unique input allocated 209 MB vs 37.75 MB stock. Early sharing did not predict the second half. |
| Can true streamed input avoid retaining the descriptor array? | Exactly hashed 1M outputs; 8K/64K spool used 1.46/2.56 MB allocated vs 37.75 MB resident. Peak RSS was about 14–16 MiB vs 84 MiB in separate processes. One temporary file used 36 MiB for all-unique input, about 72 KiB–576 KiB for repeats. |
| What does spooling cost against the best resident sorter? | At 64K window vs resident adaptive, the measured medians were about +24% time all-unique, +25% on a phase shift, and +7% for repeated input. Warm temporary I/O only; no claim about real cold disk or write durability. |

**Native result.** Three real stores with 667, 11,624 and 20,421 occurrences produced identical plan SHA and full bundle bytes. At 20,421 occurrences, dedicated sort fell from 3.19 to 1.21 ms, while manifest reads and verification alone cost 28.55 ms. Total native plan/full medians were mixed in paired tests; the isolated speedup is not an end-to-end result.

**Wider native holdout.** A 515-object store with 204,307 occurrences (1,191 unique) produced the same 120,186,282-byte bundle and identical plan digest. Across five pairs, planning was 27.9% slower at the median and full export was 5.1% faster at the median, with mixed directions. Planning still allocated about 132.5 MB in both builds. The wide run reinforces leaving the runtime option unselected.

**Boundaries.** A 524K deliberately common-prefix shape was ~12% slower with the guard; an already sorted shape was ~9% faster. Spool stages only temporary fixed records, not an object-store format. It buffers each run independently and needs capped fan-in to give an arbitrary-scale bound. No checksum shortcut, source-record removal, or external deployment.

See [reading and transfer notes](SOURCES.md), [reproduction](REPRODUCE.md), [actual paired tests](raw/native-paired.tsv), and [the checked export-only patch](patches/guarded-export.patch).

The exact applied candidate passed eight focused and five race-enabled top-level tests, including bundle/delta readback and native proof paths; the single-file standard-library build passed. Direct patch compatibility after MA27 also passed, not a cumulative performance test. The full repository suite was not run.

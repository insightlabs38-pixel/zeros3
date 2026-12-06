# MA219: Size verified bundle buffers from the manifest plan

**EFFECTIVE: select one allocation per needed scratch buffer and
format chunk-digest errors only on failure.** Full and delta readers
already compute a checked ordered inventory and exclude out-of-bounds
record lengths; derive the maximum logical edge at the same pass.
Allocate payload storage only when actual payload occurs and decoded
scratch only when an encoded payload occurs. No changes to callback
order, wire hashes, CRC/digest checks, or durable import publication.

| Reader-only, exact outputs | Heap/request | Allocation count |
|---|---:|---:|
| Tiny full bundle | 1.578 → 1.056 MB | 51 → 32 |
| 1,200 raw full chunks | 2.142 → 1.449 MB | 4,996 → 1,395 |
| Wide full bundle | 1.600 → 1.272 MB | 248 → 55 |
| Mixed delta | 1.732 → 1.198 MB | 1,160 → 392 |

Raw full file reads stay at six. Smaller 32/128 KiB front buffers
were cheaper in heap but raised them to 158/41; keep 1 MiB for now.
The initially attractive geometric-growth policy regressed wide
native full import (2.46 → 3.04 MB), unlike this planned bound
(2.46 → 2.39 MB). Native wide changes-only was essentially flat.
Native catalog full import used 3.04 → 2.57 MB, tiny full 1.88 →
1.36 MB; timing is mixed and disk-dominated, not a throughput claim.

Two separate executions of the controlled panel: 1,560 exact verified responses and 575,328
ordered chunk/reference proofs; compare digest and full returned
statistics. 150 native full/changes-only imports independently restored
all bodies and checked exact snapshot descriptors. 960 direct reader
fault/fragment cases preserve bytes, transport error and diagnostic.
See full bounds, exact source and qualification receipts below.

Exact source SHA-256:
681c236c08b86ba38937e7ff287a5cbe9f43a83df119622668a62f3e5890fb76.
12 focused top-level race tests (including their parser and crash
subtests), standalone build, file vet and zero-fuzz comparison passed.

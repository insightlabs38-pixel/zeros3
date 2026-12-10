# MA786 — Full native replay from experimental compressed blocks

Exact DF63 semantics with the MA784 payload-only decoder. Test-only ReaderAt supplies unchanged logical bytes to the original flat/grouped scanner after the regular header, so checks, per-record apply and full namespace replay still run. The flat scope is unsealed fixtures; never intercept an already sealed log. First-attempt fixture binding missed the flat logical wrapper; no partial first run was pooled. Checked exact live and archived maps and counted actual block loads.

| 64 KiB compact fixture | Framed bytes vs raw | Memory-backed CPU | File-backed CPU | File-backed allocated bytes |
|---|---:|---:|---:|---:|
| Flat overwrite | 0.675 | 1.024 | 1.025 | 1.012 |
| Grouped overwrite | 0.627 | 0.982 | 1.046 | 1.013 |

Nine interleaved trials of five warm checkpoint-disabled reopens. Both file-backed compact lanes cleared the 25% framed-size / 10% median extra CPU gate versus raw replay. The 256 KiB flat file-backed lane did not (1.112 CPU) and needed more scratch. No storage-format change: the original native log remained on disk, the auxiliary file was used only to test reading compressed blocks, and source offsets/index metadata stayed in test memory. Actual bytes on disk, recovery after writing compressed data, cold-media latency and crash behavior are unproven.

The actual sealed-history engine already uses level-six DEFLATE and whole-frame targeted 256 KiB blocks; raw cannot be its only comparison. [MA789](../MA789/PLAN.md) examines that stock disk and native CPU baseline before any codec proposal.

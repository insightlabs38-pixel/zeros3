# MA51 exact authority transfer with lower temporary allocation
**EFFECTIVE for scoped planning and import allocation.** No change to wire format, transfer bytes, capability decisions, validation, or stored data. Qualifies the typed wire, per-stream record marshal scratch, and verified import scratch against the original DF39 source.

| Isolated step | Stock → selected |
|---|---:|
| Plan 512 records ×324 refs | 48.84 MB → 355 KB allocated; 340,000 → 46 allocations |
| Typed references alone, same plan | 23.46 MB allocated |
| Marshal destination reuse alone, same plan | 25.73 MB allocated |
| Real import of the 5.41 MB authentic full closure | 20.32 → 15.25 MB allocated (25% less) |

Eight independent plan size/order receipts matched, including held references. Four full/thin, grouped/loose native wire SHA-256 receipts matched completely, and the receiving stores reopened and returned the exact whole body and ranges. The authentic thin transfer was 3,165 bytes in both builds; the patch did not reduce transfer size. The old-peer fallback/reopen, native signed replication, sync export, interrupted transfer and staged-tail tests passed, as did the focused race detector and one-file build. The tighter 1 MiB batch control exercised native staging without changing the protocol.

Timings were isolated and local; the import benchmark did not show a consistent latency win. The planning measurements describe metadata construction, not whole network transfer. All implementation, reproduction instructions and receipts are preserved under this audit only.

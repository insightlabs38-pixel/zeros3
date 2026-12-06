# MA105: exact native DEX replay slot representation

**EFFECTIVE for allocation, not a demonstrated speedup.** The qualified candidate stores the same validated restore information in 16 bytes per slot instead of 24, and reuses the output buffer for private reads. It does not change the wire, lookup results, writes, component callback contract, or generic source reads.

| DEX replay | Baseline allocated | Qualified allocated | Change |
|---|---:|---:|---:|
| Loop 2.3.2 main | 70.62 MB | 62.35 MB | −11.7% |
| Calendar 24 main | 41.22 MB | 34.96 MB | −15.2% |
| KISS 229 main | 11.84 MB | 9.84 MB | −16.9% |
| KISS 229 secondary | 3.47 MB | 2.58 MB | −25.7% |

The five-process timing confirmation had Loop 323.4→330.5 ms and Calendar 164.4→175.5 ms. Ranges overlapped. The larger Loop improvement seen during exploration did not repeat, so there is no runtime promotion claim. Physical output bytes and allocated memory are distinct; these are allocated bytes during local decode, not peak RSS or HTTP performance. Loop’s 958,319 slots include 69,724 delta-linked operands. The patch retains their original ordinals and the original per-space dependency order.

Two independent throughput experiments stayed out of the candidate. Per-space bitmap scanning added 0.72 MB on Loop and did not help consistently. Single-walk, 32 KiB slabs reduced confirmed Loop median to 273.2 ms, but allocated 782 objects versus baseline’s 324, and did not improve Calendar (168.8 vs 164.4 ms). 8 KiB slabs increased churn further. Preserve both as possible large-object lanes, not default changes.

90 native cases across 15 original binaries matched encoded metadata, ordered component digests and original bytes. 60 replay callback receipts reused backing storage and interrupted both passes; 70 generic source receipts matched physical read ranges, order, slot sequence and error result. No change to either two-pass component acquisition or historical read authority. [Method](METHOD.md) · [Reproduce](REPRODUCE.md).

The scoped managed root suite, race-enabled fidelity subset, standalone vet and single-file executable build passed for the compact layout. Both slab sizes also matched all 90 native wire receipts and 60 callback controls; they were not promoted or qualified as the compact production candidate.

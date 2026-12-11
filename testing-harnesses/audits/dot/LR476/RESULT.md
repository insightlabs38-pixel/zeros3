# LR476: bound the rank table to selected pack roots

Native 8,192- and 32,768-key published namespace generations, both without and with newer overlay entries. Compare full decoded ranks, a 1,024-root filtered map with full object decode, and the same subset using the existing validating `objectRoot` projection and one reusable UUID buffer. Each projected rank matched the verified full map; the scan still visits the namespace and validates persisted row encoding.

| Namespace | Full allocations / wall | Filtered, full decode | Filtered, projected |
|---|---:|---:|---:|
| 8,192 clean | 2.75 MB / 3.08 ms | 1.52 MB / 1.82 ms | 82 KB / 0.82 ms |
| 8,192 overlay | 2.74 MB / 3.49 ms | 1.51 MB / 2.43 ms | 82 KB / 0.97 ms |
| 32,768 clean | 11.01 MB / 10.80 ms | 5.85 MB / 6.10 ms | 82 KB / 3.10 ms |
| 32,768 overlay | 10.96 MB / 11.04 ms | 5.80 MB / 10.83 ms | 82 KB / 3.97 ms |

Projected mode was faster in 7/7 paired rounds of all four lanes. The 82 KB is allocated during rank scans with a deliberately fixed 1,024 candidates, not whole-store memory. No O(1) CPU claim. The initial harness did not publish an actual namespace generation and was stopped by fixture verification; the retained original diagnostic is not a benchmark result. Next compare exact output pack identities and end-to-end rewrite allocation with the projection enabled only for actual selected batches.

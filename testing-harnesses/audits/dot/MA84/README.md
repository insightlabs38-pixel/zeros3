# MA84: Pack publication and model front-end I/O

**EFFECTIVE.** Closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b, lines 121049–122070 through complete Safetensors/GGUF parsing, with adjacent pack validation as an ancillary path. Apply LR50 capped.patch first, then [selected-after-lr50.patch](patches/selected-after-lr50.patch). Nothing modifies the engine on the audit branch.

| Retained | Evidence |
|---|---|
| One verified create pass | Native layout, record hashes and original footer still verified. Parity hashes the exact bytes supplied by that scan, and confirms its body digest before publication; ordinary verify still computes its own digest. The 32.28 MB archive pack consumed 64.59→32.31 MB of logical reads; three parity sidecars and one mixed raw/DEFLATE case matched. Five paired ratios against the LR50 control were 0.84, 0.81, 0.78. The independent duplicate-digest tap was mixed. |
| Lazy staging only for a single stripe | Real 5.92 MB healthy pack wrote 5,926,912→0 filesystem bytes; median 27.23→17.29 ms. Damage and truncated footer still installed with exact backup; same read work. Held lock, bad seal, double loss and existing output were refused independently. Ungated lazy streaming added 25.17 MB when the last stripe was damaged and is not selected. |
| GGUF private refill buffer and disposable strings | Qwen's actual header retained the identical metadata/layout fingerprint, at 9.93→1.10 MB/op and 303,864→631 allocations, with exactly six reads and 6.29 MB each. No weights were fabricated or silently treated as present: only the pinned publisher range was fetched. |
| Exact Safetensors parser and I/O | Reuse the tensor name map for duplicate detection and final lookup, sort by the same total order, and enforce actual byte counts. OLMo header allocation 170,096→156,672 B/op; timing minor/noisy. Full 453,864 B GPT2 reload is exact. Injected short input/output returns an error instead of padding or claiming a complete rebuild. |

13 public model artifacts/header snapshots qualified; related checkpoint headers can be identical, so not 13 independent model families. The complete tiny GGUF made the adaptive read-window case look excellent (1 MiB→64 KiB), but Qwen gained two reads and 327,680 B, so only equal-I/O reuse is retained. No wire or persisted storage change. See [raw native and race receipts](raw/native-controls.txt), [paired timing](raw/bench-summary.tsv), and [reproduction](code/run.sh).

Focused upstream root tests also passed including native pack parity, GGUF lifecycle, and 1 GiB sparse Safetensors encoded/proved in 11.65 s at 64.06 MiB peak heap growth. This is a focused run, not the entire repository suite.

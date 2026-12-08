# MA648 DF55: exact startup receipts, less work per file

**Measured candidate, qualification pending.** Stock DF55 spends approximately 89% of the large-fixture cache-open time on the per-entry physical receipt, not on directory enumeration. Replaced that startup-only Stat/FileInfo conversion with the same stat call, EINTR retry, block units and error-to-zero policy. No cache format, proof or budget changes. The screened streaming-name traversal omitted the sort but removed debris while enumeration was still active; the measured gain is not a reason to switch to it.

| Cache files | Stock allocated bytes | Direct stat bytes | Name traversal bytes |
|---:|---:|---:|---:|
| 128 | 62,840 | 36,216 | 54,584 |
| 4,096 | 2,084,240 | 1,232,272 | 1,723,232 |
| 12,288 | 6,409,752 | 3,845,632 | 5,175,672 |

At 12,288 entries, two pin medians were 15.93–18.50 ms across A/A anchors and 13.90–14.09 ms with the direct receipt (11.5–24.9% faster relative to the individual anchors). At 4,096 entries, the latter was 3.50–3.71 ms vs 3.93–7.30 ms; noisy anchors limit the time claim. Twelve warm reopen measurements per pin/arm/size, 288 samples altogether. All opens independently matched st_blocks, did not open any cache handles, removed the owned unrelated file and re-read verified page samples. No device-cold or full server-start claim.

Preserved unified candidate, exact source hashes, independent A/A raw records and reproducible harness. The qualified DF51 overlay remains separately pinned to MA639; this candidate applies to stock closed DF55 only.

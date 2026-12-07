# MA277 complete: widening the exact Gear recurrence is slower

**NEGATIVE_WITH_EVIDENCE.** Preserve the chosen MA276 four-byte recurrence as stock. Generated 8- and 16-byte variants compute every identical intermediate mask predicate in input order and fall back to the exact stock tail. The comparison measures the full boundary finder and whole-file chunk enumeration, not just an inner arithmetic fragment.

| Width | First CPU, median range across cells | Second CPU confirmation | amd64 function text |
|---|---:|---:|---:|
| 8 | 1.158–1.302× | 1.145–1.288× | 615 B |
| 16 | 1.582–1.816× | 1.600–1.961× | 1,659 B |
| 4, A/A | .923–1.040× | .937–1.039× | 277 B |

Every run verifies 32,000 randomized or structured starting ranges against the same native boundary and complete enumeration signatures across four data shapes and three input widths. The amd64 listing has 81/161/362 instructions and 3/38/98 stack-pointer references for 4/8/16. This suggests register pressure and extra instructions, but does not measure retired branches or prove causality. Different architecture/toolchain behavior is not assessed.

No engine changes. Keep four-byte arithmetic; widening a scalar expression is not a free vectorization substitute. Do not alter Gear boundaries or adopt an architecture dependency on the strength of this result.

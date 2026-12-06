# MA121 complete: CLR signature admission and collection

**EFFECTIVE for transient allocation.** Reuse the reference count from strict admission when sizing the physical encoder's compact slot array; use 24-entry local scratch for signature coordinates as they are appended to that array. The input, grammar, slot budget order, wire format and persisted bytes do not change.

| Admission + count + collection | Allocated bytes before → selected | Allocations before → selected |
| --- | ---: | ---: |
| Roslyn 4.14 | 2,094,256 → 143,488 | 34,477 → 84 |
| Newtonsoft.Json 13.0.4 | 324,944 → 15,488 | 6,495 → 8 |
| CoreLib Linux x64 10.0.4 | 1,530,168 → 57,216 | 31,461 → 10 |
| Linq Linux arm64 10.0.4 | 79,896 → 4,224 | 1,793 → 4 |
| FSharp.Core 10.0.100, high spill | 1,963,736 → 575,872 | 21,559 → 162 |

The 56-file census admitted 272,147 signatures; the patch removes exactly that many extra count parses in one pass over this sample. Only 327 signatures need more than 24 references, including 141 on three FSharp releases; exact append spill remains. Of 535,400 references, 57,931 use one byte and 477,469 two bytes; synthetic cases independently require correct four-byte and non-minimal width handling.

**Alternatives retained:** count alone isolates work elimination; scratch alone isolates allocation. Retaining up to 128 spill capacity offered diminishing bytes saved and keeps more transient state alive. A primitive-only grammar shortcut provided no allocation benefit, was timing-sensitive, and adds a second grammar entry. A sticky kind-conflict marker saves one byte per heap entry, but its isolated timing was neutral and it changes admission internals; leave it for separate review. No alternative is needed for the chosen patch.

On a separate quiet six-file replay, admission + count + collection ran at 0.54–0.67× baseline median time per fixture; allocations matched the original benchmark. [Quiet control](raw/quiet.tsv).

**Whole codec:** encode allocation counts fell 28.8–36.8% across four files, but total allocated bytes fell only 0.74–1.69% because other stages dominate. Decode allocations were exactly unchanged. Four paired whole-process CPU ratios ranged 0.951–1.018× (median 0.980×); stock A/A was 1.039×. This is not evidence of a whole-codec speedup.

**Exactness:** all eight changed lanes matched admission, capacity and ordered native signature slots on 56 DLLs each. The selected implementation also passed 56 complete DLL object round trips with exact metadata, ordered parts and stats, 282 parameterized native cases, 36 race-instrumented receipt comparisons and 38 focused root tests; standalone build and vet passed. The independently retained fast grammar passed 2,512,378 parser comparisons under coverage-guided fuzzing. Reusable changes are under patches/. See [reproduction](REPRODUCE.md), [stage receipts](raw/stages.tsv) and [follow-up](FUTURE.md).

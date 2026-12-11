# MA1518: price high-entropy LZRC rescue against real DEFLATE fallback

Compare the current cold native encoder, unconditional attempts, and a repeat anchor on the otherwise rejected block. The test alters only the encodeNative gate, not the separate dictionary/trial policies. Every one of 1,680 selected outputs decoded byte-for-byte. Cap checks, exact native/DEFLATE selection, and block/record proofs remain in effect.

| 80-record cohort | Stock chosen bytes | Repeat-anchor chosen bytes | Delta |
|---|---:|---:|---:|
| Real Git xz | 5,242,880 | 5,242,880 | None |
| Real FFmpeg xz | 5,242,880 | 5,242,880 | None |
| Go test executable | 2,107,881 | 2,107,881 | None |
| Pinned Go source | 1,524,773 | 1,524,773 | None |
| Synthetic copies within DEFLATE distance | 1,773,380 | 1,766,729 | −0.38% |
| Synthetic long-distance copies | 5,242,880 | 3,506,019 | −33.1% |
| Synthetic late copies | 5,242,880 | 3,997,964 | −23.7% |

There is a real codec blind spot on the constructed long-copy controls, but none of the 320 ordinary records improved. In the short-copy case the existing DEFLATE fallback already captured almost all the available redundancy, and invoking LZRC substantially increased encode work. Unconditional attempts spent far more time on both unchanged archives. Keep native gating; no production rescue default. A future candidate needs a real encrypted/compressed-but-duplicated family and a CPU budget rather than a larger synthetic gain.

Use the supplied test-only engine diff/fixture and MA1510 archive hashes at DF71/72. Timing in the raw receipt was exploratory, not counterbalanced.

# MA4046: small DEX read-window capacity

Two real DEX fixtures rebuilt exact managed bytes and kept the
same aggregate work counters, ordinary and race. The change sizes
the allocation only; cold/near-end ReaderAt offsets and lengths
were identical at 4,095 B, 14,772 B and 1,060,921 B.

| MGS1 replay | Stock → bounded allocated per replay | Time median |
|---|---:|---:|
| API24 DEX (14,932 B) | 1.609 → 0.577 MB | 0.967 → 0.731 ms |
| API28 DEX (14,772 B) | 1.609 → 0.577 MB | 0.914 → 0.722 ms |

Seven rotated rounds of ten replays each; bounded won all seven
paired timings on both small fixtures. Allocated bytes fell
about 64%, with the same requests and same number of allocation
calls. These are complete in-process MGS1 replays, not a serving
p95 or a larger DEX benefit. MA4060 qualifies the single clean
size bound in producer/native/race and verifies its inverse.

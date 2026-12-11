# MA1600: multipart ETag scratch and proven-completion reference capacity

DF73/74. Compare decoding each stored part ETag into a reused
16-byte scratch buffer versus allocating bytes per part.
Proof-based completion separately reserves its bounded reference
list capacity. Both keep the same ETag formula, object hash,
part ordering, presence checks and fallback read.

| Valid parts in each isolated ETag | Allocations per 12 ETags, stock -> scratch | Allocated bytes per 12 |
|---:|---:|---:|
| 8 | 120 -> 24 | 2,304 -> 768 |
| 1,024 | 12,324 -> 36 | 197,424 -> 816 |
| 10,000 | 120,036 -> 36 | 1,920,848 -> 832 |

All 360 isolated ETags exact. At 10,000 parts median process CPU
for the batch fell from 9.23 to 5.38 ms; this is not whole-upload
latency. The live test uses six signed parts for each of sixteen
26.84 MB completions, then validates a signed range crossing a
part boundary. In the existing opted-in zero-read completion path
(425 refs), combined allocated bytes were 30.4–30.8 KB versus
51.4–120 KB stock. The first stock pair is noisy; the quieter
pair is about 40% lower, largely from reference capacity.
Ordinary completion still reads 425 chunks in every arm and uses
about 28.5 MB, so these changes don't speed up normal reassembly.

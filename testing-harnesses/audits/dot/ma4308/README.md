# MA4308: native bounded manifest reads trade calls for bytes

Actual reader calls and authenticated timestamps on physical records
from exact signed pages. The experimental helper accepts gaps only
within a small validated bound; existing other callers still require
strict adjacency. One pack per run, 64-record and 256 KiB caps,
unchanged per-record header/digest checks. No integration into LIST
in this stage, and no media-I/O or remote latency claim.

With no manifest-cache hits and a 256 B permitted gap:
- Dense: 512 → 8 reader calls; 51,712 → 172,672 bytes; isolated elapsed
  0.500 → 0.314 ms, six of six pairs.
- Interleaved: 512 → 96 calls; 51,712 → 153,216 bytes; elapsed
  0.487 → 0.340 ms, five of six pairs.
- Gappy unique payloads: 512 calls and 51,712 bytes both ways.
- Peak reader buffers were 262,188 bytes in all these panels. Sorting
  without merging helped some elapsed/alloc measures but did not cut
  calls. A 512 B ceiling found no additional runs in these layouts.

Ordinary/race exact on all six physical/warm mixes; all decoded
creation timestamps match the incumbent. Test a bounded integrated
signed path before extrapolating the small isolated elapsed gains.
MA4312 does that over the scratch-only LIST baseline (MA4300).

# MA4144: independent bounds on ten genuine complete Zstd frames

Official zstd 1.5.7-generated inputs: 4 KiB, 96 KiB, 384 KiB,
3 MiB, and concatenated short+long, each on cURL and nginx release
tar bytes. Explicit no-model short/long controls are separate.
Both native lanes reconstruct identical compressed bytes and
independently verified decoded hashes, with the same modeled-block
and multiblock counts. Three rotated ordinary rounds per arm.
The combined arm includes the independent small unit-reader factor.

| Real fixture | Stock → combined allocated MB | Largest active change |
|---|---:|---|
| cURL 96 KiB | 55.58 → 17.77 | Position ring |
| nginx 96 KiB | 55.68 → 17.88 | Position ring |
| cURL 384 KiB | 56.64 → 20.71 | Position ring |
| nginx 384 KiB | 56.55 → 20.63 | Position ring |
| cURL concatenated | 120.99 → 83.24 | Short frame only |
| nginx concatenated | 118.72 → 80.97 | Short frame only |

3 MiB active-memory controls allocate the same in every variant;
no-model histories and rings allocate the same too. Concatenation
used a generic reader and retained stock unit-buffer sizing.
Median elapsed improves 3/3 on each 96 and 384 KiB combined
control, not uniformly on 4 KiB, long or concatenated fixtures.
This supports guarding the complete short replay reserve, not a
global speed claim. [MA4160](../ma4160/PLAN.md) ports only history
and position ring sizing, with exact native archive
restart controls and both Linux builds still required.

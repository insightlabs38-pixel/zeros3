# MA4836: reuse authenticated paged rows instead of a sizing pass

On the current DF123/124 owner, all arms first validate the snapshot and
use the bounded response writer or its canonical paged-row branch. No raw
legacy frame lends bytes. Small responses, full descriptor APIs, portable
identity, storage format and auth are unchanged. Normal and race signed
body/parity checks and TLS early-close control passed.

| 24k rows / 6.29 MB | Median allocations MB, A / reuse / B | Median elapsed ms A / reuse / B | Reuse beats both timings |
|---|---:|---:|---:|
| Ordinary paged | 47.322 / 38.897 / 47.320 | 88.51 / 63.77 / 87.61 | 2/3 |
| Race paged | 57.864 / 41.211 / 57.792 | 714.50 / 316.70 / 781.66 | 3/3 |
| Ordinary legacy (unchanged) | 37.375 / 37.375 / 37.375 | 73.47 / 72.31 / 62.89 | 0/3 |
| Race legacy (unchanged) | 46.849 / 46.778 / 46.964 | 1346.42 / 1307.39 / 945.47 | 1/3 |

Retains the frame that stock paged validation was already creating. Removes
a typed row re-encoding for this response, and exact length helps the
client avoid chunk concatenation. Candidate had one 661 ms ordinary
outlier; the legacy control shows noise even when code is unchanged.
Strong enough for an independent holdout, not default or a standalone
qualification. MA4832's approach avoids making the full frame in the first
place; don't add the savings across these incompatible alternatives.

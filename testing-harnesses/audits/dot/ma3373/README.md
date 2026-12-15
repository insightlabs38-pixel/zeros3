# MA3373: dense age selection is the one-pass downside

Native published rows, 192 keys with eight history entries
each. Zero-to-dense selections and protected suffixes matched
the incumbent in ordinary and race. No mutation was applied.

| Aged entries per row, no keep-last | Stock µs | Append | Bounded reserve | Stock → append allocation |
|---|---:|---:|---:|---:|
| None | 366 | 78 | 77 | 541,168 → 496 B |
| One at head | 391 | 164 | 147 | 595,728 → 121,104 B |
| Three at head | 353 | 225 | 210 | 650,384 → 314,000 B |
| Six at tail | 366 | 353 | 339 | 732,304 → 601,744 B |
| All eight | 363 | 395 | 400 | 781,456 → 779,920 B |

Reserve-on-first-selection did not fix the fully selected case.
With two protected tail rows, even the all-expired input
selected six per key rather than eight and improved. Preserve
the exact count-only and independently qualified prune pieces;
the eager single-pass age variant is held pending
[MA3374](../ma3374/PLAN.md)'s dense-backoff test.

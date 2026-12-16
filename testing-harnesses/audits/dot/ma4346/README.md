# MA4346: non-overlapping probes remove most escape-heavy penalty

Signed first/continuation responses and arbitrary-byte XML checks
match stock ordinary and race in all three word-probe variants.
Native 120 normal and 20 race measurements. Allocation controlled
at effectively the same bytes in each density panel.

| Plain XML case | Stock CPU | Overlapping word | 8-byte backoff | 32-byte high-bit backoff |
|---|---:|---:|---:|---:|
| Long ASCII | 2.728 ms | 2.503 | 2.605 | 2.683 |
| Escape heavy | 3.374 ms | 3.827 | 3.314 | 3.217 |
| Mixed | 2.063 ms | 2.113 | 1.961 | 2.023 |

Six paired four-page medians. 8-byte and high-bit backoff beat
stock in only 3/6 and 4/6 on escape-heavy; they address the
overlapping regression but do not establish reliable generalized
gains. Not selected. The actual CMake name-width test remains a
separate holdout.

# MA2688: in-place prefix partitioning for exact bundle inventories

Runs the actual DF89/90 bundle sort/unique against a first-word comparator
and a first-byte MSD partition followed by per-bucket sort. No second
descriptor array. Exact sorted rows and contradictory-length rejection
passed normally and under the race detector. Timings include an equal
input clone. None of these modes changes the engine yet.

| Input | Stock | Word comparator | In-place partition |
|---|---:|---:|---:|
| 8,192 real CMake members | 2.10 ms | 3.08 | 0.84 |
| 100K unique | 28.80 | 23.26 | 22.99 |
| 100K clustered repeats | 15.63 | 15.85 | 7.87 |
| 100K spread repeats | 34.65 | 22.31 | 12.18 |
| Already sorted | 2.23 | 2.36 | 2.40 |
| One digest | 2.96 | 3.09 | 3.34 |
| Same first 8 bytes | 74.29 | 56.16 | 53.82 |

Each arm allocates exactly the same bytes. Timings are five-run medians.
The partition's already-ordered and one-digest penalty makes an ordered
guard worth testing; wall time here is not full bundle export latency.

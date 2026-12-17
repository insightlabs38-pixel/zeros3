# MA4878: independent signed descriptor holdout

Real ext4, DF123/124 exact source, Go 1.27.0. Stock controls write a
buffered known-length response. The selected candidate writes the same
bytes from the verified compact manifest. A different input block yielded
3,073 and 12,289 references for 192 and 768 MiB objects. Real signed
TLS HTTP/2, per-response activation counts, escaped metadata, early closes,
and byte-exact subsequent reads held in both lanes.

Process medians combine both buffered arms. Allocation covers server plus
client, not peak heap. Wins are against both controls in the same round.

| Lane | Input MiB | Clients | Metric | Buffered | Compact | Wins |
|---|---:|---:|---|---:|---:|---:|
| focus | 192 | 1 | Allocated MB | 2.193 | 0.355 | 3/3 |
| focus | 192 | 1 | Process CPU ms | 1.948 | 1.055 | 3/3 |
| focus | 192 | 1 | Wall ms | 1.484 | 0.754 | 3/3 |
| focus | 192 | 4 | Allocated MB | 8.323 | 1.444 | 3/3 |
| focus | 192 | 4 | Process CPU ms | 10.896 | 3.754 | 3/3 |
| focus | 192 | 4 | Wall ms | 5.861 | 2.235 | 3/3 |
| focus | 768 | 1 | Allocated MB | 12.264 | 1.232 | 3/3 |
| focus | 768 | 1 | Process CPU ms | 17.345 | 4.230 | 3/3 |
| focus | 768 | 1 | Wall ms | 14.274 | 2.912 | 3/3 |
| focus | 768 | 4 | Allocated MB | 34.269 | 4.847 | 3/3 |
| focus | 768 | 4 | Process CPU ms | 50.096 | 12.991 | 3/3 |
| focus | 768 | 4 | Wall ms | 26.869 | 6.430 | 3/3 |
| race | 192 | 1 | Allocated MB | 1.365 | 0.406 | 3/3 |
| race | 192 | 1 | Process CPU ms | 25.166 | 15.913 | 3/3 |
| race | 192 | 1 | Wall ms | 21.912 | 9.423 | 3/3 |
| race | 192 | 4 | Allocated MB | 9.221 | 1.787 | 3/3 |
| race | 192 | 4 | Process CPU ms | 175.062 | 51.900 | 3/3 |
| race | 192 | 4 | Wall ms | 88.957 | 27.217 | 3/3 |
| race | 768 | 1 | Allocated MB | 12.219 | 1.451 | 3/3 |
| race | 768 | 1 | Process CPU ms | 204.071 | 62.781 | 2/3 |
| race | 768 | 1 | Wall ms | 172.304 | 36.818 | 3/3 |
| race | 768 | 4 | Allocated MB | 46.722 | 6.852 | 3/3 |
| race | 768 | 4 | Process CPU ms | 876.893 | 246.475 | 3/3 |
| race | 768 | 4 | Wall ms | 445.249 | 123.696 | 3/3 |

Narrow candidate only. No extrapolation to retained or closure responses,
remote latency, peak RSS, or deployment by default.

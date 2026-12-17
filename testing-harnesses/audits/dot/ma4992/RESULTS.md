# MA4992: second observed read memo is exact but held

All seven ext4 controls passed ordinary and race: unchanged bytes, alternate
serialization, a legitimate different object, damaged extent, truncated,
missing and wrong file type. Both source observations still happen; only
exact byte equality can bypass re-parsing. No collector behavior changed.

Four rotated ordinary Ext4 pairs (sizes representing decoded sidecar JSON,
not live signed collector throughput):
- 48 entries: 106→99 KB; 0.66→0.72 ms.
- 768 entries: 1.76→1.61 MB; 11.50→11.67 ms.
- 4,096 entries: 9.39→8.97 MB; 71.24→76.60 ms.

The bounded memo buys only modest cumulative allocation savings, retains
raw bytes between reads, and did not improve elapsed medians. Hold; do not
remove the second read or validate using cached mtime.

# MA4014: remove duplicate direct-range destination allocation

Four genuine signed ranges were byte-identical with no fallback,
with exactly the same filled bytes, windows, raw bases and payload
counts in ordinary and race. This experiment did not reuse decoded
windows between calls. Medians across five interleaved normal pairs:

| Range | Allocated stock → caller destination | Time wins |
|---|---:|---:|
| 4 KiB | 766,992 → 762,944 B | 4/5 |
| 128 KiB | 2,015,552 → 1,885,392 B | 4/5 |
| 1 MiB | 12,027,728 → 10,980,112 B | 2/5 |
| Wide | 23,146,312 → 21,107,504 B | 4/5 |

The allocation difference matches a second output-sized buffer.
Elapsed results are not a general serving claim. MA4030 checks
the clean, isolated change with short EOF, exact destination
length, whole reads, native builds and inverse. Per-request
verified-window retention remains a separate MA4016 decision.

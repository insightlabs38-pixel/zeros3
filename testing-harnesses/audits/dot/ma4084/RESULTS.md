# MA4084: hold the duplicate CLR IL count optimization

Roslyn's 2,472 component replay matched exact bytes and charged work, ordinary and race.
The two independent shortcuts avoid repeating the checked table/IL
counts in aggregate sizing or the checked IL count before emission.
Keep the aggregate body/signature budget and exact final slot count.

| Ordinary arm | Allocated bytes (median) | Median elapsed | Paired elapsed wins |
|---|---:|---:|---:|
| Stock | 266,131,576 | 0.910 s | — |
| Reuse aggregate counts | 263,766,784 | 1.189 s | 2/5 |
| Reuse emit count | 263,766,784 | 1.302 s | 0/5 |
| Both | 261,401,992 | 1.250 s | 1/5 |

The best allocation saving was 4.73 MB (1.78%) per replay, but
the elapsed controls do not support a faster default. Keep the
reproducible experimental source, not a clean integration patch.

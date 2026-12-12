# MA2151: Write grouped authority framing into one exact-size allocation

Benchmarks isolate the staged record encoder; no physical writes are timed. Actual curl source bytes give pin records with 1, 4,096 and 34,000 pieces; a 64-piece delta-shaped record tests sketch and base fields, and a native reconstructed representation supplies a separate root control. Every frame, absolute length, inner/outer CRC and decoded pieces match stock.

| Wire frame | Scope | Paired allocation | Paired CPU | Paired wall |
| ---: | --- | ---: | ---: | ---: |
| 98 B | Pin | 0.412× | 0.567× | 0.577× |
| 2,403 B | Delta-shaped metadata | 0.275× | 0.305× | 0.408× |
| 135,233 B | Wide pin | 0.169× | 0.241× | 0.321× |
| 1,122,066 B | Oversized pin | 0.145× | 0.289× | 0.327× |
| 178 B | Native rep | 1.198× | 1.029× | 0.984× |

Medians of seven pairs for direct framing plus exact sizing. Prefix fusion alone is worse for the smallest pin (1.324× allocation, 1.186× CPU); exact sizing is what makes this combination viable. The current rep wire remains unchanged and should stay on stock framing. Next gate is measuring the actual durable grouped writer, not turning isolated CPU into a publication-throughput claim.

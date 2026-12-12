# LR690: Avoid a misleading CRC crossover at power-of-two lengths

LR688's power-of-two series often shifts only two length bits. The algebraic implementation does more work as the number of set bits in the protected length grows. Reuse the prior Go benchmark's exact same CRC32C paths, but include irregular near-boundary lengths and widths actually seen in grouped authority frames. Seven repetitions per size; native warm CRC-only comparison.

| Payload excluding inner CRC | Set bits in protected length | Algebraic / native CRC time |
| ---: | ---: | ---: |
| 1,019 B | 10 | 2.94× |
| 1,023 B | 3 | 0.87× |
| 2,043 B | 11 | 1.60× |
| 2,047 B | 3 | 0.35× |
| 4,091 B | 12 | 1.06× |
| 8,179 B | 12 | 0.59× |
| 135,220 B | 5 | 0.015× |
| 1,122,053 B | 9 | 0.003× |

Do not use a 2 KiB cutoff based on LR688. The first conservative wider scope to test in the complete writer is at least 8 KiB of generated protected bytes. Reader verification is untouched. The raw CRC operation is only one part of framing and a smaller part of durable publication.

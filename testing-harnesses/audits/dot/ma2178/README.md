# MA2178: Reuse freshly computed prices for missing CDC chunks

On a feature-cache miss, the optimizer computes fallback compressed prices for raw chunks that are not stored, then serializes those prices with the feature entry. The cold path was not passing that array to its CDC option. The option then compressed the same original bytes again. This experiment passes the existing array through and checks it after the existing component/CAS presence checks, before recompressing available source bytes. Unpriced entries keep their original fallback.

The native holdout publishes actual 128 KiB curl/zstd bodies as pins, prunes and reclaims the original CDC, verifies exact original reads, and clones matching empty/warm cache state. All 56 full plan projections match exactly.

| Fixture, empty cache | Missing CDC references | Fresh price calls | Extra recompressions stock → candidate | Paired CPU | Paired wall |
| --- | ---: | ---: | ---: | ---: | ---: |
| Curl | 15 | 9 | 9 → 0 | 0.802× | 0.786× |
| Zstd | 6 | 6 | 6 → 0 | 0.916× | 0.878× |

Medians of seven paired measurements; wall wins six (curl) and four (zstd). Warm plans already do no such recompression and show no systematic improvement. Allocation remains essentially flat. This is a cold-cache attributed speedup on missing CDC pricing, not a blanket claim about all first plans.

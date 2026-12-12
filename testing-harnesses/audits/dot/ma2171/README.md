# MA2171: Incremental generation query on the already optimized writer

Rebuild the durable publication holdout with the qualified typed closure check (MA2158), wide record framing (MA2162), and full decoder sizing (MA2167) present in **both** arms. Toggle only the validated generation query MA2163/MA2168. All 70 store copies preserve exact grouped-journal file digests, sync counts, and reopened bytes.

| Pieces | Paired allocated bytes | CPU | Wall |
| ---: | ---: | ---: | ---: |
| 1 | 0.993× | 1.109× | 1.029× |
| 64 | 0.948× | 0.891× | 0.957× |
| 1,024 | 0.949× | 1.041× | 1.017× |
| 4,096 | 0.947× | 0.891× | 0.912× |

Wide pin allocation wins all seven pairs in each lane; timings are mixed. The representation allocation varies and has no repeatable wall gain; do not change that path. The defensible incremental result is **about 5% less allocation on wide grouped writes**, not the isolated generation-read reduction.

Apply the generators in order MA2158, MA2162, MA2167, MA2163; then this experiment's detail-only sizing correction, then MA2168. The probe leaves full materialization sizing on the complete path and does not allocate the unused piece table for the validated generation path.

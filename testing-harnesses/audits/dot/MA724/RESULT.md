# MA724: native word comparison passes frozen authentic-name screen

Closed DF62; independent 1,440 Go source path names and 1,440 ZeroS3 docs/harness names chosen by deterministic hash. Go lengths median 35 B and neighbor common prefix 20 B; ZeroS3 lengths 56 B, common prefix 39 B. No tuning after held-out acquisition. Seven interleaved triples per case; page output samples exact in both comparator modes, same inventory, and timed key counts exact.

| Names | Checkpoint page 1 CPU | Checkpoint page 20 CPU | Replay page 1 CPU | Replay page 20 CPU |
|---|---:|---:|---:|---:|
| Go | 0.892 | 0.971 | 0.844 | 0.948 |
| ZeroS3 | 0.802 | 0.998 | 0.799 | 0.839 |

Paired allocated bytes ~1.000 all lanes. Preregistered checkpoint gate passes, and replay controls show no adverse median. Long-prefix favorable cases are not a claim for small or first-byte-different comparisons. Native list is not signed network latency. Clean producer guard and affected race tests remain separate. No branch except audit/dot modified.

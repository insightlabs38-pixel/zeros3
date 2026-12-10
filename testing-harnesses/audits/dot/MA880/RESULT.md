# MA880: reusing checked SST blocks helps when inference needs a full traversal
First native performance experiment pinned directly to verified closed DF64. Four SSTs × nine rotated pairs = 72 exact construction receipts. Stored root IDs, ordered digest roster, reconstructed sample ranges and full source bytes matched. This candidate only feeds bytes already retained for the normal checked budget pass into the old inference logic. It still decodes the same inputs for inference and preserves the same first restart choice, all validation and error precedence.

| Fixture | Source payload reads avoided per build | CPU ratio | Allocated byte ratio | CPU pairs won |
|---|---:|---:|---:|---:|
| wide raw | 8,192 | .886 | .893 | 8/9 |
| wide Snappy | 8,192 | 1.009 | .977 | 4/9 |
| LZ4HC control | 75 | .994 | 1.004 | 5/9 |
| source-derived curl | 4,860 | .906 | .983 | 6/9 |

CPU gain is workload-specific; allocations are most responsive on uncompressed metadata-heavy tables. All four initial inputs had to inspect the entire table, so this doesn't prove overhead or behavior with an early valid restart pair. [MA885](../MA885/PLAN.md) separately holds out early and delayed actual native pairs and 16 KiB source fixtures before any clean selection. MA881 measures the separate cost of validating the framing without constructing unused key/prefix memory.

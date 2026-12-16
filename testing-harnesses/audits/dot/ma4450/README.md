# MA4450: actual late-span retention on ext4
Each mode starts from its actual initial Parquet files, then publishes only
changed keys. All original/current signed bytes and final deep verification
matched, ordinary and race. Below are allocated bytes for the full test
store from native file blocks, including journal and metadata.

| Late distribution / layout | Before | Retained | After prune + ordinary GC |
|---|---:|---:|---:|
| Localized / append tail | 1,392,640 | 1,404,928 | 1,404,928 |
| Localized / rank recluster | 1,392,640 | 2,613,248 | 2,613,248 |
| Localized / fixed prefix | 1,380,352 | 1,757,184 | 1,757,184 |
| Spread / append tail | 1,392,640 | 1,404,928 | 1,404,928 |
| Spread / rank recluster | 1,392,640 | 2,764,800 | 1,400,832 |
| Spread / fixed prefix | 1,380,352 | 2,740,224 | 1,388,544 |

Thus identical late-edit counts and similar current Parquet size do not
determine whether storage remains allocated after normal GC. MA4454
prices explicit repack as a separate step. This is a small ext4 fixture,
not cloud billing, rewrite latency, or a recommendation to retain histories.

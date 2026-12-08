# LR360: one batched immutable segment amortizes real optimizer supersession

Four genuine MA696 replacement batches, ranging from 1 to 57 same-key writes. 48 actual writer SIGKILL boundaries plus eight complete controls; 25,396 full-key checks compare exact unaffected values, covered old/new entries and retired misses. A single fsynced replacement data segment and full-key generation record react atomically to a killed writer at process-visible rename. The retirement batch masks alternating changed keys without exposing old packed values. The completed put lane also rejects an explicitly stale publisher. No unstable-name reuse or per-record fallback from tombstones.

| Family | Changed old keys | Batched new data + manifest blocks | Separate new data blocks alone |
|---|---:|---:|---:|
| Babel | 1 | 8,192 | 4,096 |
| Svelte | 1 | 8,192 | 4,096 |
| TypeBox | 57 | 40,960 | 233,472 |
| Vue core | 2 | 8,192 | 8,192 |

TypeBox saves about 82% against separately updated data files even before accounting for their own publication metadata; this one batch uses two file fsyncs, versus 57 for independently fsynced body files. Both comparisons actually materialize ext4 files. No staging budget match to LR357 until leased indexes and old live bytes are charged together; use per-pass batches, not one manifest per replacement. This is not native optimizer integration, physical power-loss proof or a meaningful single-write optimization.

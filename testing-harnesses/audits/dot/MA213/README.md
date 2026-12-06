# MA213: Existing V4 readers can adopt sparse alignment gaps

**TESTED OFFLINE PREVIEW.** Authoritative journal binding is unchanged.
Padding is inserted between existing pages in an isolated copy; offsets,
trailer CRC and generation SHA are rebuilt. Each page's stored bytes,
dictionary and order are exact. The ordinary selected MA211 engine,
not a modified reader, opened every result through its native proof.

| 16,384-object fixture | Actual added logical B | Old jointly aligned B | New jointly aligned B | Allocated bytes added |
|---|---:|---:|---:|---:|
| Early insert | 4,002 | 0 | 1,212,416 | 0 |
| Boundary churn | 1,553 | 0 | 1,200,128 | 4,096 |
| Hot updates | 4,092 | 0 | 1,212,416 | 4,096 |

72 native scratch publications: 54 rotated pilot and 18 strengthened
controls. All zero-gap tests reproduced the original entire digest.
Checked 13,008 live and historical bodies or exact absent results across
old and new readers; versions and proof bindings agree. Explicit one-
and four-worker opens passed. Timings are diagnostic only: full journal
verification remains and host variance was material.

This produced aligned ranges but did not share a physical extent,
accelerate compaction or reduce local space. ENOTSUP on this ext4 mount
was measured in LR139. A future adoption lane would need actual copy-on-
write support, a sustained retention advantage, crash-safe publication
and a representative old-reader test through reclaim. No selected
patch or feature flag. The proof harness is portable to a supported
filesystem without changing existing zero-dependency reader behavior.

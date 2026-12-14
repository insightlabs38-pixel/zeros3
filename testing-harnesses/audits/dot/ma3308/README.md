# MA3308: Finished authority batches kept unnecessary payloads

The 32-step stale-plan ring only needs successful unique digests.
Stock kept finished step pointers, so closing temp files did not
release their memory closures or the rest of the plan objects.
Two independent arms clear finished closure bodies or replace
full ring entries with the digest slice plus outcome.

Directly observed at the 32-step retirement cut in a real
signed run into stores holding authority bases, both ordinary
and race:

| Variant | Full finished steps | Retained closure capacity | Other chunk rows | Missing-map entries |
|---|---:|---:|---:|---:|
| Stock / duplicate stock | 32 | 231,435 B | 220 | 102 |
| Release body only | 32 | 0 | 220 | 102 |
| Compact ring / both | 0 | 0 | 0 | 0 |

All variants retain the same 110 unique chunk descriptors, with
no live temp handles at the sampled cut. This counts ring-owned
reachable data, not process RSS or all live transfer memory.
Each signed run produced the same outcomes, transferred stats,
listing order and versions for 37 keys, and its rerun was
unchanged. Official equivalent, partial failure, lost reply,
and mixed-partition groups passed in both lanes. No changes to
admission, networking, chunk hashes or order.

Select only compact bookkeeping for [MA3311](../ma3311/PLAN.md);
it avoids altering the closure reader's ownership lifecycle.
[Normal](raw/focus.log) · [Race](raw/race.log)

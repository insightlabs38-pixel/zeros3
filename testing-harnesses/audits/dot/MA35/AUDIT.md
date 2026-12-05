# MA35: how pack accounting can use less work

## What is selected, and what is not

`packUsagesForState` supplies per-pack record totals, live/dead stored bytes and reclaimable bytes. Maintenance uses the resulting totals after counting the authoritative reachable digests. It still performs its existing mark, candidate gates, source byte budget, holder/quarantine guard, source reads, verification, copy, publish and retire steps. This work must not skip verification, loosen the 50%-live policy, change retention roots, or extend the byte budget.

A dense scan starts from the locator and probes liveness of each physical primary. When there are very few live digests in a resident locator, reverse the operation: ask the exact locator for each marked digest. The mark already owns flat arrays; it does not require new sorting or allocation. Iterate chunk digests, determine simultaneous manifest membership, and then iterate manifest digests absent from the chunk set. A record can be an inline manifest *and* a chunk under the original bookkeeping. Skip unindexed/loose digests, dictionary records the original code excluded, and open segments. Use `best` (not the first level hit) for tier and duplicate precedence, including retirements. Accumulate the same integer fields on the same pack index; comparison ignores iteration order but not any field or chosen physical record.

The sparse switch is conservative: maximum resident level population is a lower bound, not a sum double-counting repeated digests. The two live tables' sizes are an upper bound on union size. Require at least 4,096 in the largest level and no more than that level /64 live entries. For tagged or persisted run levels, stay on the original full-scan path. This preserves streaming read behavior, row-checked fallback/rebuild behavior, and avoids turning a cold scan into disk point probes. The branch makes no model of user traffic. It also keeps live rows with multiple locations aligned with the stock hot-tier preference instead of crediting each copied row.

Fresh dense resident layouts can skip iteration wrapper work too. Only one resident level, with no retired-pack bitmap, means the published primary array already has one eligible locator choice for every digest; a direct typed loop uses that exact array. Multiple levels, retired locations, tags and runs take the existing scan if not on the rare sparse arm. Neither shortcut changes the pack format, the S3 route, or on-wire data.

## Independent alternatives

- **Dense liveness/manifest probe reordering** can avoid an empty manifest-table probe and double membership tests but is not uniform across sparse/dense and manifest/loose mixes.
- **Existing run merge used on four resident levels** avoids repeated per-row locator lookup for many duplicates. It allocates additional cursor state and was not promoted from the constructed topology alone; live packs frequently use one resident level.
- **Ungated exact lookup** is excellent where few digests survive, but has dense regressions and no cold I/O guarantee; do not use it globally.
- **Dispatch shape** is measurable: inline, outlined cold helper and out-of-line stock scan are not interchangeable compiler layouts. Preserve them separately. Do not claim a general win in every fallback workload; prefer the explicit specialized proof and measure dense fallback on the deployment target.

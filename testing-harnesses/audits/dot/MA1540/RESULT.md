# MA1540: one offload planner and upload patch

**Use this bundle if taking both the planner and uploader.** Apply
`offload-planner-upload-df7172.patch` with zero fuzz to
`7f46a23d99a45afe261c205eeb7067023cfeaf32` (engine blob
`6eacd949501922ae8a80a1a84cfdabaf6434440a`). This combines
[MA1527](../MA1527/RESULT.md) and [MA1534](../MA1534/RESULT.md) with
one regenerated source seal and unchanged producer digests. Take
this instead of stacking their source-sealed patches.

The four changes reduce standalone local rereads, multipart
allocation, live-set conversions and observer digest conversion.
No bundle-key, pack format, threshold, grouping, quota, or
provider trust change. Full remote readback and local checks remain.

Native normal/race exact: signed ranges after reopen (72 each)
and original whole objects across standalone, bundle and actual
multipart buffer reuse; verified per-part retries and completion
ordering; observer groups (4 current, 12 history, 4 snapshot,
1 multipart) and accounting; read/recall/collect and raw spans.
Six focused normal tests and five race tests passed; Linux amd64
and arm64 built. Component performance receipts apply to their
measured subpaths only, not aggregate WAN throughput.

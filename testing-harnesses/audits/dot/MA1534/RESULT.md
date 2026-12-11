# MA1534: binary live set and borrowed verified root digests

**Preferred planner patch** when picking both MA1529 and MA1532.
Apply `offload-planner-binary-roots-df7172.patch` with zero fuzz
to DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`, engine blob
`6eacd949501922ae8a80a1a84cfdabaf6434440a`. Use this **instead
of** MA1533, which is still available as the smaller patch.
It is separate from the MA1527 upload changes.

Preserve every root check and the observer enumeration order. The
offload observer gets the existing validated manifest digest bytes,
and uses the old reference path for active multipart and derived
refs. Reuse the scan's binary set for pack usage. No format, remote
verification, quota, bundle grouping, or physical selection change.

Native paired evidence: [MA1529](../MA1529/RESULT.md) and
[MA1531](../MA1531/RESULT.md) measured about 26–27% less allocation
from binary usage; [MA1532](../MA1532/RESULT.md) independently
measured a further 7.7% on the release fixture and 27% on its
snapshot/multipart history fixture. Do not multiply percentages
across different histories. No upload-latency or network claim.

Normal and race matched exact root-observation order, length and
digest sequence (4 current, 12 history, 4 snapshot, 1 multipart)
and every pack accounting field. Each mode also passed 60 exact
signed ranges after reopen, read/recall/collect, retirement through
GC, and raw remote spans. Linux amd64/arm64 passed; one source
seal regenerated and all producer digests unchanged.

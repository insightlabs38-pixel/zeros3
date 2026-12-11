# MA1612: multipart pagination without sorting discarded entries

Pinned DF73/74 base `6a060cad098a2347326645d02fff33bf072a0d93`,
engine blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`.
[Apply this patch](multipart-pagination-df7374.patch) independently
from completion workspace patches.

- ListParts: bounded integer probe on large uploads returns a page
  only when a further in-domain part proves truncation. Otherwise,
  the compact bitset produces the exact page; small maps and
  unsupported domain entries retain the comparison sort.
- ListMultipartUploads: apply the existing compound marker before
  sort, use typed comparison, and only copy delimiter prefixes that
  will actually be returned. Preserve group suppression, markers,
  checks and tie order. Zero-sized pages still validate their bucket.

[MA1610](../MA1610/RESULT.md) and [MA1611](../MA1611/RESULT.md) show
the synthetic high-cardinality savings. Production tests include
2,201 actual stored parts after reopen, a replacement, the upper
part-number boundary, and seven signed pages per mode, plus
the established grouped, Unicode, restart, marker and 1,200-upload
traversal controls. Ten normal/nine race, zero fuzz, current source
seal with unchanged producer checksums, Linux amd64 and arm64.
No stored index, mutation, or format change.

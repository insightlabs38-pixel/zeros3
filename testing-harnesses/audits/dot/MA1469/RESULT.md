# MA1469: reusable combined compact-manifest allocation patch

This is the exact-capacity ZMF4 writer from [MA1461](../MA1461/RESULT.md) and the narrower, single-digest-aware reader from [MA1468](../MA1468/RESULT.md) combined against DF71/72. Use this combined patch rather than stacking both standalone source stamps. No format, validation, on-disk bytes, cache layout or producer-key changes.

The combined source passed five normal and five race checks, including 21 signed native PUT/GET pairs with exact object/manifest roundtrips, canonical goldens and mixed generations. Final stamped source reconstructed with zero fuzz and built on Linux amd64 and arm64. Allocation measurements are in the two standalone audits; this check shows compatibility, not an additional whole-request speedup. [Combined patch](zmf4-bounded-read-write-allocation-df7172.patch)

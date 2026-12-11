# MA1293: clean early serial snapshot proof alternative

Standalone against DF69/70 engine blob
`a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3`, or the incremental
patch on the exact [MA1281](../MA1281/RESULT.md) engine. Both reconstruct
SHA-256 `8d3f90c84e3fac89964c1cd9a21ed54fdf0663ecfc450c9b4a9be579862b9d67`
with zero fuzz and unchanged producer keys. Use one patch form only.

For the same eligible already-owned single pack, derive the sidecar
before PUT and release the snapshot immediately after PUT. Retain only
the derived index and identity; the independent HEAD/full SHA readback,
original held-file identity, stub construction and stub overlay checks
still precede publication. No extra worker or changes in bundle,
multipart, transport, store format or remote semantics.

Nine selected normal and nine race groups cover exact signed ordinary
single/bundle/multipart, recall/reopen, producer identity, raw/blocked
ranges, native recode/offload and the cache/scan controls. Linux supported
amd64 and arm64 builds are preserved separately.

This is an alternative to the late MA1281 proof, not an additional
memory optimization for its PUT phase. [MA1286](../MA1286/RESULT.md)
measures the shorter readback lifetime, while [MA1290](../MA1290/RESULT.md)
shows the longer time to first PUT and no blanket completion gain. Keep
both choices explicit; no default starts overlap.

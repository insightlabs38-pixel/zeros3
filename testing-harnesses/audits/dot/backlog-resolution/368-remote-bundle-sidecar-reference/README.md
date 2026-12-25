# 368: Verified partial remote bundle reads
Held reference, owner DF151 exact source blob 41fabe8c60e7769a411d3dde0321347790e42840. Actual native full bundle containing 64 authentic CLDR slices plus an 8 MiB real ELF slice, full checked native in-place baseline. Actual owned local native S3-compatible test server, signed HEAD and exact conditional ranges. Trusted sidecar generated from locally verified complete export, exact descriptor frame, manifest digest and spans, encoded chunk offsets and native codecs. Sidecar SHA from local trusted export result, exact expected ETag and length, native per-chunk verification and selected whole file SHA; selected file bytes identical to full checked native view. No external service, credentials or format changes. Full native backing store deep verification passes.

| Selected file count | Baseline full transfer | Partial actual bytes | GETs |
|---|---:|---:|---:|
|1|4,071,154|30,590|3|
|8|4,071,154|53,710|17|
|16|4,071,154|79,696|33|
|65|4,071,154|4,072,917|223|
|65 coalesced|4,071,154|4,077,796|104|

All partial figures charge 29,804-byte sidecar. One HEAD/arm. Sparse selection gives 98–99% less transfer compared with full download; whole-bundle selection should use full transfer. Coalescing at full selection reduces request count but not transfer bytes; partial local wall times are single-run measurements, not production remote latency claims. No remote partial whole-bundle proof claim: correctness relies on an independently authenticated sidecar tied to exact verified export and individual content proofs. Production needs durable remote version identity, atomic sidecar publication/recovery, bounded streaming parser and planning, cost-dependent range versus whole transfer decision, and broader qualification. Preserve this as a separate follow-on.

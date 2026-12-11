# MA1299: qualified retained-version lookup via the shared cursor

Standalone against DF69/70 engine Git blob
`a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3`, or add-on to exact
[MA1298](../MA1298/RESULT.md). Both reconstruct SHA-256
`d5aa59674447faf363b94780f7f3f39167dabd7b3f96b8f626ec92e687bd5abf`
at zero fuzz; use one form. Producer keys were unchanged.

The internal version lookup scans and validates all encoded fields
under the same lock but materializes only the first match. Live and
frozen overlays are consulted as before. No change to manifest/CAS
proof, restore publication, wire format or public S3 APIs.

| 112 persisted versions, conservative baseline with shared full decoder | Allocated bytes, old → point | Median µs |
|---|---:|---:|
| Hits | 33,312 → 320 | 26.44–27.55 → 4.69–4.95 |
| Miss | 33,312 → 32 | 26.45 → 4.78 |

All 160 point cells matched exact results and resolved manifests.
The fixture executes replica metadata inspection and restores exact
bytes on both persisted shapes. Five targeted normal and five race
groups passed, plus amd64 and arm64 builds. The optional unrelated X9
archive replay skipped because archived input trees were not present.
Timings cover lookup, not full transfer or final restored-object latency.

# MA1411: scope-corrected offline staging bundle

Base: `7f46a23d99a45afe261c205eeb7067023cfeaf32` (DF71/72). This standalone candidate replaces the historical MA1403 bundle, which remains on hold. It combines MA1401's release of no-longer-needed inputs and written payloads with the MA1398-tested descriptor reuse. It does not require applying another staging patch first.

The staging handle guard is now `offlineRepack && !verifiedRaw`. The private marker is set only in `Store.repack`; its current entry paths are the exclusive repack command and offline authority archive placement under the mutating authority command's exclusive store lock. Live `maintainOnline` never sets it, including when its checkpoint is nil. The existing isolation bit still has the same error-handling meaning. The memory changes are independent of the marker. No format, verification, or publication-order change.

The scope table directly checks offline ordinary, offline verified-raw, online default, online checkpointed, and zero-value settings. Native receipts exercise exact serial/parallel pack identities, real writer ownership, online relayout under load, and staged recovery. The independent MA1398 offline benchmark measured roughly two-thirds fewer opens; the qualification here is not a new speed claim.

Qualification passed: 20 normal and 20 race tests, two normal and race recovery cuts each, Linux amd64/arm64 builds, unchanged producer keys, and zero-fuzz reconstruction with SHA-256 `cfa41ea6277f3f22ebf0b451c0e60d77a8f00e591cc9782a6d2f77043589be4e`. This is targeted qualification, not the full root suite.

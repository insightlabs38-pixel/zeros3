# MA409: reuse canonical-materialization staging scratch

**Selected in the closed-DF48 audit overlay.**
Native canonical materialization reads each missing content chunk from the planning file before CAS staging. Reuse a grow-only operation-local scratch slice. CAS staging owns its temporary files, not caller memory; an asynchronous flush never sees the reused slice. Verify SHA-256 before invoking the existing add-by-authenticated-digest path. Existing CAS hits don't need scratch. No durable bytes change.

The paired native 96-chunk case (one preexisting) allocated 7.49 MB → 0.79 MB; the 38-chunk case 2.93 MB → 0.44 MB. Native readback matches every chunk; a mismatched would-be materialization fails closed. Allocation-only microbench code is also supplied, but its timings exclude actual file work and aren't a production improvement claim. C17/DF30 and cross-format proof, race and exact-chain gates are recorded in the MA410 evidence.

Reproduce on the MA411 overlay with MA409 and MA410 patches, plus the included native tests. Scope is canonical materialization and the synchronous casBatch staging ownership, not unrelated ingest.

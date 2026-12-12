# MA2377: audit patch compatibility after DF84/85 integration

Read-only upstream `1e8387833974f850320e4300b07b1a7cdcfc0d91`, engine `2c3f5c89579a6155faf6cfce667ff9c952576f7e`. DF84 adds bounded windowed-delta reuse. DF85 adds quiet-segment accounting and hot small-pack merge; the latter touches the same maintenance function as our retained-hint improvement. Do not apply an old producer stamp or overwrite these upstream changes.

Recover 352 root files from the immutable connector tree manifest, then regenerate the independent binary/sparse metadata, retention hint and whole-prefetch changes on this exact base. Verify old audit invariants, restored bytes, new DF84/85 controls, new producer digests, clean patch application and both Linux builds. This stage is compatibility qualification, not a benchmark reusing old branches or a claim that patch speedups add. Publication continues only on audit/dot. Pending.

## Qualification

Recovered all 352 root Go blobs and rechecked the engine against Git before editing. The combined result `88807f85719f326529a6f1edcbcacbacc1a98e98` passed 19 focused tests (including DF84 pool/frame/proof, DF85 quiet rent/restart/idle/merge, signature/codec read and all three audit areas) and six focused race checks. Exact reapplication, new producer checksums and Linux amd64/arm64 builds passed. ARM was not run and the full suite was not repeated.

`df84-85-remote-follow-ons.patch` applies only to the stated DF84/85 engine. It does not contain the unqualified pipelining, coalescing, descriptor-borrow or admission candidates. The independent DF82/83 patches and receipts remain available. Reproduce via `bash ma2377/run.sh`.

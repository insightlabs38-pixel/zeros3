# MA2377: audit patch compatibility after DF84/85 integration

Read-only upstream `1e8387833974f850320e4300b07b1a7cdcfc0d91`, engine `2c3f5c89579a6155faf6cfce667ff9c952576f7e`. DF84 adds bounded windowed-delta reuse. DF85 adds quiet-segment accounting and hot small-pack merge; the latter touches the same maintenance function as our retained-hint improvement. Do not apply an old producer stamp or overwrite these upstream changes.

Recover 352 root files from the immutable connector tree manifest, then regenerate the independent binary/sparse metadata, retention hint and whole-prefetch changes on this exact base. Verify old audit invariants, restored bytes, new DF84/85 controls, new producer digests, clean patch application and both Linux builds. This stage is compatibility qualification, not a benchmark reusing old branches or a claim that patch speedups add. Publication continues only on audit/dot. Pending.

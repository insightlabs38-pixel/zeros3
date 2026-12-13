# Qualification method and recovery boundary

- Base: `690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd`, source blob `fdb3c553890488ad1c9da2f38c94a96513e60944`. Verify the downloaded Go inputs against the Git tree before building. Verify the three archive fixtures against MA2777's existing manifest.
- Generate only the segment-seal capacity change. Regenerate the source map and producer source stamp; producer closure digests must match the owner. Reapply the candidate patch with no fuzz and compare the entire resulting source.
- Do not rerun the already published MA2811 performance matrix. Compare its immutable complete-file hashes against the standalone V1, V2 and V2 race outputs. Separately run existing rollover, reader/sealer, migration and recovery controls. Record native amd64 and arm64 builds.
- The resumed machine had an older disk snapshot. The later unpublished receipts were absent. The current standalone logs are fresh qualification of the reconstructed inputs, not a claim that an earlier unfinished process completed.

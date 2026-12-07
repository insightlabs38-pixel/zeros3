# Reproduce MA262

Selected base: `zeros3.go` from MA252 exact (SHA-256 `07a02e3744092941709c82ac6d7e7488b8a4aec4b9969c5e0e817d497f1bcb0e`) with closed DF46 root tests. Apply one patch independently with `patch --fuzz=0 -p1`. Selected source SHA-256 is `109f96379773673517a4d7a452e0d8b57d19fe58f2deb7d31994903214d32612`; early dispatch preview is `00998f7de9c2786005786e328a7e38c229728fac94c886b8e018dea50be9d568`. The very first isolated lab instead applies on MA260 owned preview and uses the .txt test after removing .txt.

Go 1.27, GOMAXPROCS=2, GOGC=73, pinned two-CPU mask, ext4 store/TMPDIR. Run the tests with the exact candidate source. The historical fixture needs checkout history for dfbbc8b95a25814840a124df0b88be3d1ad44008, or the normal native `ZEROS3_BINCACHE` with that commit's binary. Initial lab failure was an incorrect synthetic store fixture; encoded directly instead. Initial exact compile corrected an unused test import. Native runs without historical context cannot build the pre-feature binary; the corrected full run passed with the verified native fixture.

- Native: `go test -v -count=1 -run '^(TestMA262CompactPanel|TestDF45ProducerIdentity|TestFB09BinaryManifestGolden|TestFB09MixedManifestsAndBundle|TestDF40PrefeatureBinaryManifests|TestP2_ManifestCacheIntegrityContract|TestP2_ServedManifestRejectsInvalid|TestP2_RangeReadsMatchReferenceOnEveryLayout|TestRange_.*|TestHeadObject_.*)$'`.
- Race: `go test -race -v -count=1 -run '^(TestMA262CompactPanel|TestFB09MixedManifestsAndBundle|TestP2_ManifestCacheIntegrityContract|TestP2_ServedManifestRejectsInvalid)$'`.
- Cold: `go test -v -count=1 -run '^TestMA262ColdStorePanel$' zeros3.go ma262_compact_test.go ma262_cold_test.go`. Compare paired median arm 1 over baseline arm 0; arm 2 is stock A/A.
- Single file: `go build zeros3.go && go vet zeros3.go`.

The exact test's stock wrapper uses the pre-change service decoder/reader around the shared binary parser. The binary row validation itself is intentionally identical; independent golden and mixed-store tests are included below the old-wrapper differential.

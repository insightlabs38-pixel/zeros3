# Reproduce MA183
Go 1.27; apply patches/selected.patch on MA182 SHA-256 1d69b3bed7ce42821874f2556f6b66f2b06baf9f9a701285d4e2010e0c648b7b or run code/gen.py BASE | gofmt. Expected MA183 SHA-256: 1c255adc5b7d98f1a2290678d95ac9ff77aefb68b24d231d2507ff4bcbc5fe99.

Use original root tests/testdata plus code/signed_test.go for separate baseline and selected test binaries. Set LR119_CORPUS to the verified LR118 held-out curl release and TMPDIR to ext4; run TestMA183SignedMultipartPanel twice per binary, alternating order, pinned P2 and P4, GOGC=73. Add code/proof_test.go for native and race subsets. Reapply patch and verify source equality, then build/vet the single-file engine.

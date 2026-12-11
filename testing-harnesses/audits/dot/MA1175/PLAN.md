# MA1175: independent portable builds of the two maintenance patches

After each patch independently passes its native exactness/race gates,
compile its stamped single-file source for Linux amd64 and arm64 with the
pinned Go toolchain, no CGO. Maintain separate binaries/source hashes and
check Go build metadata. These are portable builds, not arm64 execution
or combined-stack qualification. Publish receipts, not binary blobs.

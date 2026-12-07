# Reproduce MA261

Start from MA260 owned preview SHA-256 `745c8367f94ebb3a9a1dafd5da7aaa15fe327c055552497b9cf0b866d8a8f4e3`. Apply the retained lab patch with zero fuzz to get `4c93c34824be4fbde75ab4e8768bd852899ffb744ecd95607ab62dd2ef6685b1`. Copy the Go test into the same folder. Go 1.27, `GOMAXPROCS=2 GOGC=73`, ext4 TMPDIR, one pinned two-CPU mask.

`go test -v -count=1 -run '^TestMA261BundleManifestReadPanel$' zeros3.go ma261_bundle_test.go`

Raw output has format, record width, storage proof eligible, repeat, arm, operation count, cumulative heap bytes and elapsed ns. Use median paired candidate/old and A/A ratios.

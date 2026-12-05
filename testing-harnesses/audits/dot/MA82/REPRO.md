# Reproduce MA82

Use closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b and Go 1.27.0. Verify raw/source.sha256. Set MA82_FRAMES to LR48's wide fixture directory, built by its fixtures.py. Use code/fixtures.py with LR49's mapdata.full and MA80's random-stored.plain to create MA82_EXTRA using liblz4 1.10.0. Authored corpus contents do not appear in committed raw logs.

- Apply selected.patch, or invoke code/variants.py SOURCE NEW_SOURCE decode,hint,build,analyze,buffer,checksum and gofmt. Variants can be named separately to isolate effects. The untuned patch omits hint.
- Copy frame_test.go, extra_test.go, edge_test.go, and digest_test.go alongside the selected source. Run go test on explicit Go filenames. Compare receipt lines against stock; exclude digest_test.go on stock or other variants without the stream checksum implementation.
- Generate direct decode/rebuild paired functions with code/block_variants.py DECODE_SOURCE BUILD_SOURCE block_variants_test.go; use with the stock file, frame_test.go and block_bench_test.go. The synthetic repeating fixture is explicitly separate from real native block controls.
- For the real frame benchmark, run BenchmarkMA82Frames with a pinned affinity, GOGC=54, and GOMAXPROCS=2. Use rss_test.go to prepare one direct recipe into MA82_RECIPE, then rss.py against stock/selected binaries. The replay check reads the same precomputed recipe and does no analysis in the measured process.
- For signed reads, set MA82_PARQUET to pinned testdata/p7 and use signed_test.go. Run native LZ4 and streaming Brotli tests from pinned zeros3_codec_test.go lines 689–962 plus their fixture directories; run the selected signed/frame/digest tests under race. Build and vet the standalone file and verify exact patch reapplication.

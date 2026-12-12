# MA1812: many-source real-byte holdout for private stage descriptors

Uses the MA1811 prototype during raw/hot offline carry. Actual 24 native packs containing edited blocks from the official Go SSA source tar, with a regular manifest and 7,023 carried records. Three rotated pairs: same 24 source retirements, three replacement packs, and 11,261,548 output bytes. After reopen, all 96 signed 4 KiB range checks matched. The private cache opened about 35 descriptors across staging and retired none of the old sources until normal checks completed.

Median whole-repack allocated bytes 47.75→45.10 MB (−5.5%); allocations 79,616→58,713 (−26%); median elapsed 84.8→73.7 ms. This is a modest independent gain, not a claim about warm GETs, compressed/cold carry or normal online concurrency. The actual offline lock and cache-off control are qualified separately.

Reproduce on pinned disposable source with MA1811's generator, gofmt, this root test, the LR596 corpus, ext4 **GOTMPDIR**, and `go test -short -v -count=1 -run '^TestMA1812MultiplePackStageFDs$'`.

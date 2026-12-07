# MA393: Check whether cache frame assembly needs a second payload buffer

The optimizer's disposable cache compresses a result, then copies that compressed payload into its checksummed entry frame. Reserve the exact header in the compression buffer and fill it in place after admission, avoiding the second full frame copy. Keep DEFLATE output, header, embedded entry key, CRC, space policy and temporary-file publication bytes identical.

Six interleaved medians per arm. A 4 MiB random payload stored 4,194,676 exact bytes and reduced cumulative allocations 13.57→9.37 MB and local put time 4.81→3.63 ms. A compressible mixed payload stored 1,525,004 exact bytes and removed 0.48 MB of allocations, but local elapsed increased 20.40→22.48 ms. The tiny case was negligible; budget refusal and full read-back agreed. These payloads are controlled ablations, not a representative corpus of optimizer cache values.

No default chosen: the native frame copy is not the largest controllable cost on mixed material, and frame reuse would still need the producer-identity and full planner cache gates. Reproduce the exact ablation after MA382 and run go test -v -count=2 -run '^TestMA393ExactCacheFrame$' zeros3.go ma393_cache_frame_copy_test.go.

# MA465: assemble Parquet pages once
Qualified exactness, not selected broadly. The native Parquet path joins header, definition levels and data. For uncompressed pages and compressed V2 pages (only values are compressed), assemble the final result once, keeping the compressed V1 path and length check unchanged.

- Seven producer fixtures exercise 216 retained pages, including 24 V2 and 28 uncompressed V1 pages with levels. Every original page, the whole file and every selected seam matched, with one and four workers. The existing exact parallel Brotli/LZ4 test passed.
- Two plain native file replays allocated about **13–14% fewer bytes**; their isolated page finishing needed half the allocated bytes. Native elapsed time for those two improved in both orders, but it varied across the rest of the panel.
- Snappy V2 used 24 fewer allocations and about 28 kB fewer total bytes, but native elapsed time was unstable and worse in both measured process orders. Do not select compressed V2 from allocation counts. The uncompressed-only patch is a separate follow-up A/B without that branch.

Base `b69f4b28f3f65c24bbdd57bcf3172a4c8eba51524bdcf98271c42257f847a60e`; broad `51f8a6399ef24bfe272c0d0bc8a34f3ef60dab6e55b3d98a2cd52f5c83ad13f0`. See [fixture paths](../PARQUET_QUEUE.md). Run `go test -run '^Test(MA465ParquetFinish|RepParquetParallelReplayIsExact)$' -v -count=1` then `go test -run '^$' -bench '^BenchmarkMA465' -cpu=1 -benchmem -benchtime=100ms -count=2` in A/B then B/A orders. Use MA455's receipt comparator. No claims about new on-disk compression.

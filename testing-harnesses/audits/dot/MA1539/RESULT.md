# MA1539: isolated cost of batching read-progress updates

All 18 combinations of response length, credit stride and sink
produced exact full payload bytes and credit totals. Small 16 KiB
benchmark cells bypass the meter. 4 MiB copies use realistic
32 KiB Read bursts, 8 workers on 2 Go Ps, with all per-worker buffers
and page touches outside measurement. 30 rotated benchmark cells;
the original setup-inclusive run is not used for conclusions.

A per-read meter can run allocation-free in this extracted code.
4 MiB median wall was 66.5 µs stock, 58.5/55.3 µs for 256 KiB
mutex/atomic, and 57.0/61.5 µs for 1 MiB mutex/atomic. This is
**not** an optimization claim: identical 16 KiB bypasses differed
21% in medians and 4 MiB stock itself varied 53–80 µs. No clear
isolated throughput cost was resolved. Test service path and
contended scheduling separately rather than selecting a primitive.

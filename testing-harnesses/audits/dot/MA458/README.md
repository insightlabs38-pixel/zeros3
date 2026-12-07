# MA458: periodic Zstandard history copies
**Ungated version not selected.** The existing overlap loop copies at most one distance-period per iteration. Growth from a fixed earlier source uses the already constructed periodic region and needs logarithmically many iterations. It is byte-equivalent in exact fixtures, not a universal speedup.

- Tiny distances, long overlaps: 64 KiB at distance 1 took 164,304 → 883 ns in the kernel; distance 4,096 instead regressed 674 → 842 ns. This is a fixed synthetic kernel, not object throughput.
- Authentic sequence traces: 264–2,448 sequences with overlap per fixture, less than 1.5% of each sequence stream. Estimated copy-loop iterations fell roughly 6–28%, with exactly the same bytes copied. Real parse improved about 3–12% in both orders for zlib 3/9 and curl 9, but regressed for Lua 3/9 and nginx 3. Do not deploy an unconditional replacement.
- Both variants verified exact original plaintext/representation on the 8 native fixtures and exercised periodic boundary lengths against repetition independently. Base `5c28820eead7f5248225849c8c23af1a99b3262227c8e6d57614d5a0252d08ac`; broad `59276650857c4167eaa9db1ae96ffd1c1981e4e240e6b43ba11f769566cf7d06`.

Follow-up gate frozen before measurement: only distance ≤64 and length ≥4×distance; retain a one-copy fast path and avoid changing the rest. Also see LR243's separate random-access/density measurement; the recent literature's formal periodicity result does not predict kernel economics.

Use MA455 fixture setup and both MA455 and MA458 test files. Run `go test -run '^TestMA45(5|8)' -v -count=1` and `go test -run '^$' -bench '^BenchmarkMA45(5|8)' -skip '^BenchmarkMA455Entropy/Huff' -cpu=1 -benchmem -benchtime=100ms -count=2` in both process orders. The Go benchmark only measures local CPU/allocations.

# MA1493: sparse payload starts plus sampled key fences

Compare dense starts against a format-preserving projection that indexes every 8 or 16 payload starts and routes through every 64th serialized key. The short in-group prefix sum uses the original validated lengths. The synthetic keys have irregular gaps, unlike MA1490; 20% of timed queries are misses. All 742,400 held row/near-miss checks matched the validated dense projection.

At 65,536 rows, the stride-8/64 prototype uses 73,728 bytes of logical projection versus 524,288 for dense `int` starts and 2,621,440 for stock rows. Uniform median lookup 92 ns versus 130 ns dense and 165 ns stock; local median 55 ns versus 58 ns dense and 86 ns stock. At 8,192 rows it bought 77 vs 100 ns uniform, but was tied on the tighter local trace. At 512 rows dense starts remained simpler and essentially tied or faster. These are warm grouped microbenchmarks, not end-to-end remote latency.

The type keeps the original immutable wire bytes, uses a temporary dense parse to prime landmarks in this experiment, and measures no build/resident allocator overhead. Do not keep both projections in production. Real MA1491 sidecars had 53–61 rows, and MA1494 is checking a simpler four-byte direct projection first. Retain this as a candidate for much larger indexes or memory-pressure workloads rather than adding a default or a new wire format.

Run the Go test and benchmark with the MA1490 helper at DF71/72.

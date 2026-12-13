# MA2636: price reuse of a native replica commit envelope

The native replica planner encodes the same JSON envelope
once to verify its byte ceiling and again to transmit it.
Reusing an immutable encoded value can avoid an allocation
and a full encode, but it holds extra memory during chunk
transfer. Test the stock two encodes and exact reuse only
under 64 KiB, 256 KiB and 1 MiB of retained capacity.
Use genuine curl and CMake descriptor sequences inside
paired native envelope shapes, small and wide controls,
escaped keys, and byte-for-byte comparison against stock.

This is a renderer microbenchmark, not end-to-end time,
memory pressure, transport or Go server throughput. A
full candidate must preserve both the same 16 MiB wire
bound and serial/native window behavior, and justify any
retained memory alongside active source payloads.

All 210 envelopes were byte-identical. At 256 KiB,
the four-object CMake envelope (247,115 B) retained 253,952 B
until send; median renderer allocations fell 508,288→254,144 B
and median encode time was ~0.89→0.45 ms. A 1 MiB threshold
advanced the twelve-object case to ~0.75 MB less encoding
allocation, but retained essentially all of that across
transfer. The 1.98 MB thirty-two-object control was not reused;
its timings/GC were noisy. Retain the bounded experiment, not
an assumption that full signed replication is twice as fast.

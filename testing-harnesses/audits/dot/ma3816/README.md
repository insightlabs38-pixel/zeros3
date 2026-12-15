# MA3816: verified remote read-index MRU fast path

32 and 1,024 checked stubs: exact ordered hits and concurrent immutable
payloads, and published raw/blocked remote span controls, in ordinary
and race. Fast path skips asking where an already-last key lives; does
not alter which entry gets evicted.

At 1,024 indexes, same-key activity took 0.064x and repeated bursts
0.032x stock elapsed across five pairs. At 32 indexes those were
0.294x and 0.360x. Uniform and alternating-tail medians of the MRU-only
arm stayed approximately neutral. Backward search helped alternating
hot keys but lost 5–11% on uniform; not selected.
These are warm verified stub-cache operations, not HTTP latency or
disk bandwidth. MA3846 separately qualifies the narrow reusable patch.

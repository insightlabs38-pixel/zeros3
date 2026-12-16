# MA4236: can a coarse prefix index reach the half-live sampler without a latency tax?

MA4220 exposed a 289–293 KB allocation plateau at 65,536 half-live
records. The exact candidate remains deliberately all-live. Compare:
stock per-record prefix table, the previous sorted-coordinate full
second scan called as a forced control, and a sparse 128-entry-stride
prefix recorded during the same stable liveness compaction. At most
4 KiB prefix scratch at 65,536, no extra liveness pass and no altered
random sequence, original duplicate handling, budget or verified I/O.
Test 25/50/75/100% and alternating/clustered survivors in packed index
order before widening any dispatch. At fixed size, verification must
distinguish estimate bits and sampled digest/byte sequence from just
the final identical floating-point answer. Matched warmed and verified
nonresident lanes; zero/dead and short-budget refusal controls.
Experimental function only. No production dispatch or result yet.

# MA353: Fixed stack scratch for one restartable range

**Not selected.** This screening moved the three blocked table arrays into one fixed-capacity scratch in both local and offloaded range decoders. Larger tables use the existing fallback; full table and block digest validation are unchanged. A production pack builder created the local fixtures; the exact oracle covers three block sizes and truncating/cross-block ranges, with and without request windows.

Allocations fell by two per read, but total allocated bytes rose. In the 256 KiB record / 4 KiB block case, warm windows used 11,581 B/op vs 11,496 and 11,380 controls; median latency was 33.15 vs 20.33 and 20.08 µs. For 16 KiB records the candidate added about 3 KiB per warm range. The exact cause of the allocation shape was not profiled, and this shared-host timing is a rejection screen, not a published slowdown prediction. No remote end-to-end qualification was attempted for the rejected arm.

Apply arrays.patch only to exact MA348 (1893773d977f5b3d6c954278a04eaf476b27fe6d330dd5a92f8791af34221c70). Build zeros3.go and ma353_span_test.go and run TestMA353LocalSpanExact / BenchmarkMA353LocalSpan. Raw output contains five repetitions for stock, candidate and stock repeat. MA354 asks whether a read-only validated view can avoid materialization altogether.

# MA1193: isolate verifier workspace costs from fsync noise

Use MA1190 exact verification buffers on raw and DEFLATE test packs,
both tiny and wide, with normal/max record size controls. Compare new
workspace per call, payload-only reuse, and buffered-reader reuse on
the same sequence. Keep record/header/checksum/early callback proof and
return-value equality. Report retained bytes, allocation and paired
CPU, including large→small size oscillation. Do not infer migration
latency from this kernel or use its results to weaken any proof.

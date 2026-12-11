# MA1187: buffer allocation scales with batch size

Independent performance evidence for the already-qualified MA1181
copy-buffer change, not a new patch. Six matched pairs of actual
256-pack moves carrying 25,324,857 bytes. Dry/apply IDs, bytes
carried, all retry dispositions, 36 signed checks and deep Verify
matched. The control used one fresh copy buffer per pack.

Allocated bytes fell consistently from 441.20 MB to 173.03 MB
(medians, ratio 0.392×). The 268.17 MB drop is close to exactly
255 fewer 1 MiB scratch buffers, so it is cumulative allocation
rather than a claim about peak RSS. Process CPU favored reuse in
five of six pairs but ranged from 0.194× to 1.534×. No robust
latency, device write or throughput claim. Verification and sync
semantics remain unchanged. MA1188 independently isolates
verification buffer sizing rather than compounding benefits.

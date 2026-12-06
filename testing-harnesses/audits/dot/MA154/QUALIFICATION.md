# MA154 qualification

- Exact resulting source SHA-256: `5ca732d02ed1015542b337981442616199cad55e9367847854547866f0332475`.
- Seven ordinary targeted tests passed, covering encoded parity, damage refusal, native cold and remote reads, Deflate pricing, and rebalance/recode/offload.
- Four passed under race detection, including exact parity, native remote spans, and rebalance/offload (131.857 s). Vet and single-file trimpath build passed. This is not a full-suite claim.
- Parity retained the original stored codec and bytes across 73 inputs, six dictionary contexts and eight implementations. Native recode wrote 1,561,222 bytes for 4,608,000 misplaced logical bytes, identical to its predecessor.
- Rotated timing reports characterize encoder attempts, not end-to-end compaction. The real rejected-window sequence holds the same codec and all 3,429,845 output bytes.

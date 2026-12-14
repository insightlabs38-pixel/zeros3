# MA3147 — fresh adjacent range transport on actual signed bundles

Current owner; native transport-only result. Twelve offloaded packs in
real ZeroS3 bundle objects supplied the selected member bytes. With a
4 MiB cap and a strict gap bound, a dense selection made 7 signed GETs
instead of 12, receiving 13,037,478 bytes instead of 13,031,826
(+5,652 bytes, 0.043%). A 2 MiB cap made 10 GETs. The 8 MiB cap did
not buy more. Sparse target selection stayed at six GETs and 6,744,598
bytes with every cap. Both normal and race checked 72 exact member
bodies each and ran stock whole scrub and reopen afterward.

This is neither a whole-scrub nor a WAN latency result: the candidate's
payloads were compared against previously verified local body bytes,
while stock verification still did its own I/O. MA3158 feeds grouped
bytes through a fresh copy of the actual verifier without omitting
the stub, digest, record, or index proofs. No policy change yet.

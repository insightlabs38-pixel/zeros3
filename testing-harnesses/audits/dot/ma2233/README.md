# MA2233: Direct buffer fill and header reuse during remote read-index construction

Apply `df81-remote-write-index-direct-fill.patch` against DF81 commit `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Engine blob `e4e4cad3ff94181359aea227a4cf5c75006e0fef`. This combines MA2230's read reduction with direct writes into the final index data slice. Avoids copying temporary block-table and dictionary slices. Keep the stock shared decoder, pack digest, record verification and serialized index/offsets.

MA2227 measured roughly 26% fewer ReadAt calls on blocked builders; MA2229 isolates 15.1% and 19.5% lower allocation for direct fill on blocked DEFLATE and LZRC, respectively. Raw control is essentially unchanged in allocation. No cold SSD or overall offload latency claim.

The clean test includes the pinned stock builder as an independent witness and checks 150 timed/purposeful exact output comparisons per focus/race run: 126 with real raw and dictionary-bearing packs; an additional 24 tables with a real dictionary-free blocked pack. Digest and signed lifecycle tests are included; no full-root suite claim. Copy `ma2233_test.go` and use the MA2230 matchers with `MA2233LocalReadIndexBuildExact`.

Qualification completed: 7 focused, 6 race, producer identity, Linux amd64 and arm64, and zero-fuzz patch application.

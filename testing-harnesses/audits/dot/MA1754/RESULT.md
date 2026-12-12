# MA1754: test binary component lists after removing the full inventory walk

DF79 engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`, with both arms already using the closure-only MA1753 check. Compare existing hex refs to binary piece collection for pin/delta dependencies (using the MA1744 callback), while leaving the normal per-component stat and exact length checks. Representation references retain their ordinary handling.

Seven interleaved pairs for each fixture. Each sampled row ran 12 normal availability checks and an exact ordinary copy. B5 (with and without 192 unrelated pins) allocated 293,936→270,032 B, and allocation count fell 1,824→1,152. Median time rose from 0.283→0.316 ms and 0.320→0.337 ms respectively.

Keep only the inventory-elimination patch for this path. Reducing allocation count did not pay for building and scanning the second representation on either fixture. No format/default change. To replay, apply the complete test-only engine diff at the pinned baseline, add the adjacent Go test and pinned fixture (raw/input.log), and run `go test -short -v -count=1 -run '^TestMA1754BinaryAvailabilityPieces$'` serially.

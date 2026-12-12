# MA1744: binary authority-piece marking, qualified on DF79

Target: DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Patch only the DF79 engine with `patch --fuzz=0 -p1`; the adjacent Go test is optional test coverage.

Do not hex-encode and re-parse authoritative pin/delta piece digests just to enter the binary liveness table. The optimized path is used only without an observer and only after the same existing closure checks. Ordered observer callbacks, direct-vs-transitive membership, representation closures, durability and storage formats are unchanged.

[MA1738](../MA1738/) on the prior baseline isolated this mechanism: 14% fewer allocated bytes and 26% fewer allocations with 192 additional pins, with no timing claim. The DF79 patch compares full shallow and deep results with and without observation, including exact direct, transitive, and manifest digest tables. The normal B5 relayout, authority migration/reclaim and snapshot-pin/reuse tests exercised the authenticated healthy lifecycle. Five focused checks, four race checks, Linux amd64/arm64, exact zero-fuzz patch, and producer identity verified. Packed-state and summary-lifetime experiments are not included.

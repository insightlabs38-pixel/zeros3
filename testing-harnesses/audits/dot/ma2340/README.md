# MA2340: clean constant-time verified-sidecar LRU

Pinned DF82/83 candidate. Keeps the existing single cache lock, same path/digest key, exact least-recently-used eviction order, raw-byte limit and oversized-singleton behavior. The existing index object carries the private list links and key for eviction. Cached-hit promotion no longer scans/copies the order slice; list links are cleared at eviction so a detached reader cannot retain the rest of the list through the evicted node. Authenticated bytes, parse, cold file reads and record fallback are unchanged.

MA2331 verified the same order and byte-accounting in a capacity-confined trace, and isolated a larger metadata-hit CPU reduction as resident cardinality grew. MA2339 tested signed repeated-range/rotated-range/whole reads with zero vs 2,048 seeded aliases: all 34,560 responses were exact and paired median remote bytes unchanged. The seeded repeated-range wall gain was 5–14%; timing was not consistently better for whole or rotated traffic. These are deliberately not WAN or storage capacity claims.

This is a standalone patch independent of MA2332 compact-directory changes. It updates only test-state reset calls in existing tests. Includes a separate test that compares a real offload stub against exact reference order and checks concurrent parse of the same cold key publishes and charges only one object.

Reproduce with the pinned base and `bash ma2340/run.sh`; review focus/race/build receipts and exact patch reapplication. No full suite or changes outside audit/dot.

Clean engine `078388120d5d7423bd4358ad2f1293969bbb4674` qualified: seven focused tests, two race tests, exact patch reapplication, unchanged producer contract and both Linux builds. The separate `ma2340_test.go` regression test is retained alongside the patch.

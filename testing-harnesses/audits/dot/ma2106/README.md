# MA2106: segmented, first-use compiled-cache histories
Pinned DF81 base `4074ce8cc838b1dfee37962979978d1adcefa1ea`, engine
`68fccdd48e79e20b5606cf584db1eb3a54699c46`.

Keep the exact sizing and ordered replacement of first-sighting
and scan histories. Allocate fixed ghost/scan blocks only as traffic
reaches them; purge resets populated blocks without initializing
unused ones. No admission, output, synchronization or disk layout
change; compiled data still uses the same configured resident cap.

[MA2103](../ma2103/) saw 192 KiB less idle Go heap per actual store.
[MA2104](../ma2104/) preserved that saving after sparse activity and avoided
nearly all progressive-append traffic, at a 9–13 KB full-history
retained cost. That tradeoff is cache metadata, not whole-store RSS
or a throughput promise. [MA2111](../ma2111/) found near-parity hot/loop
bookkeeping and minor extra CPU in a frequent-purge stress case.

Six focus and four race cases include native wrap and resets,
concurrent purge, exact release proofs, 54 signed lifecycle results,
fresh application, and both Linux builds. Producer closure digests
unchanged; the source stamp reflects this patch.

# Current native raw carry: positive exact reference after corrected fixture

Original reference failure is retained: the generic newPackBuilder created a non-rooted physical replacement, unlike actual repack's stagePack rooted writer. The two reference arms had identical IDs even in the original failed harness; correcting only the test staging call to actual native stagePack now matches the actual post-prune repack's exact canonical replacement. No engine change. Normal corrected full test0.

| Width | Geometry | Stock GETs | Grouped GETs | Both provider bytes |
|---:|---|---:|---:|---:|
|6144|contiguous|8|1|49,280|
|6144|spread|8|8|49,280|
|49152|contiguous|8|4|393,344|
|49152|spread|8|8|393,344|

All actual grouped payload digests, staged replacement identity, current stock repack replacement IDs, reoffloaded/recalled original survivor bytes and final deep verification match. Actual replacement IDs 01f17cd9db3622429ddf91abb94139d7f791015d02fc6b1ea3665e629475a6bf and 62036d2da07b4edb78a4986b1ca185f704aaba7df8c2e8e8eb7a4cf7df138db5. Narrow candidate should use only exclusive offline uncompromised raw sequential stage; exclude enc.note, verifiedRaw, joined, compressed or concurrent stage readers, and preserve fallback/complete staged proof. No broad network throughput claim; full native repack GET accounting is distinct from staged reference.

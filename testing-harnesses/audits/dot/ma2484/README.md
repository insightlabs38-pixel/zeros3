# MA2484: clean Verify retention candidate

Remove MA2481's measurement hooks and set the narrow reachability option only in actual deep Verify when the pre-existing notification hook is absent. Preserve whole-digest checks for multichunk or doubtful manifests and leave explicit all-verdict callers alone. Require exact engine patch reapplication, a native mix of empty, single-chunk and multichunk roots, existing integrity and parallel-report tests and targeted races. The recorded post-GC memory savings in MA2481 are not an RSS measurement. No DF87 integration or branch write.

## Result
Exact candidate de1d8314486bfd0b3e435e8e429f961dcf6ccd1c reapplied byte-for-byte. All seven focused checks and three targeted races passed, including actual mixed-size roots, damage between passes, serial/parallel equivalence, and the existing whole-proof findings. The mixed native fixture kept four multichunk verdicts from 260 roots and proved all live chunks as before. Take the MA2481 measured benefit from its separate A/A/B and post-GC tests, not from these focused validation timings.

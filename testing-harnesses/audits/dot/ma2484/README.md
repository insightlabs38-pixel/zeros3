# MA2484: clean Verify retention candidate

Remove MA2481's measurement hooks and set the narrow reachability option only in actual deep Verify when the pre-existing notification hook is absent. Preserve whole-digest checks for multichunk or doubtful manifests and leave explicit all-verdict callers alone. Require exact engine patch reapplication, a native mix of empty, single-chunk and multichunk roots, existing integrity and parallel-report tests and targeted races. The recorded post-GC memory savings in MA2481 are not an RSS measurement. No DF87 integration or branch write.

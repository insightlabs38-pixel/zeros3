# MA4934: qualify whole-store stats streaming without parser changes

Use only the streamed-view arm proven by MA4912 and the independent reopened MA4914 control. Scope the patch to an unfiltered store: retain the original implementation for bucket/prefix/point stats because narrow race timings varied. Every current and retained value is decoded and validated in the same original view/order and released at the same boundary. Remove only the temporary lists, not the timestamps, journal data, physical scan, metadata verification or reachability. The more ambitious shared parser experiments remain separate.

Qualify from pristine DF123/124: a fresh folded history reopened with exact totals compared to scoped controls, original sharing/physical/reclaim/repack and concurrent stats, authority restoration, focused retire-all, normal/race, both Linux and exact patch reverse. Allocation-only candidate, not an end-to-end speed claim.

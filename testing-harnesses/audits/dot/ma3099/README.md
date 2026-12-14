# MA3099 · Release completed roots after an actual queue split

When pending work shares the queue array, clearing only the finished
prefix prevents it from retaining completed requests. The finished
requests' results and completion signals are set first. The active
suffix, leadership handoff, durability, and no-cut path are unchanged.

A blocked production queue witness retained the old descriptor on
all five stock runs; it became collectible in the candidate's
focused and race runs while the suffix was still active. The suffix
and next ordinary write completed exactly. Fifteen tests per phase,
both Linux builds and zero-fuzz reapplication passed. Engine
`dfa27e8ebbff812ef2c3a9d66d146e0162adb1f5`. This proves retention,
not an RSS or throughput improvement. Apply separately to DF94-close.

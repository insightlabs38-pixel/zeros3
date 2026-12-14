# MA2931 · Final one-stamp grouped authority maintenance bundle

Starting from closed DF91, this package includes the qualified
MA2923 grouped append, compaction, bounded reopen and validated
peer suffix optimizations. It adds deterministic grouped-handle
close, proportional legacy regroup, and counted/sorted authority
listing from their separately qualified changes.

Both normal and race passes exercised all 13 focused groups:
304 exact signed ranges per pass, 256 true groups with no retained
owned descriptors after close, an unaffected open peer, empty,
sparse and dense legacy movement, real tomb shadowing, sorted
rosters, concurrent/cross-process maintenance and producer identity.
Both Linux architectures built. Single regenerated stamp; producer
closures remain unchanged.

[MA2930](../ma2930/README.md) is the separate whole-command
holdout: both maintenance optimizations used 4.4% less allocation
for 13→2 pack rewrites and 9.3% less on the all-live pass.
Timing varied. Pack and authority trees and all 216 signed ranges
matched. No change in default storage format and no claim of
universal command speed.

Use the full patch on original DF91 or the incremental patch on
exact MA2923, not both. Do not stack independent stamped diffs.
Reproduce with `bash ma2931/run.sh`.

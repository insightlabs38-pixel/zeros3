# MA2906 · Does DF91 repeatedly compact groups with no stale records?

LR816's unbounded model copied more than its input several times.
Inspect the actual threshold: sealed group `end` includes the entire
digest index, while `live` counts only deciding frame bytes. A group
whose seal contributes >25% can therefore be a victim even if every
record is still live. This is an inference until a real ext4 test
records startup state and repeated normal compaction on that state.

Use true DF91 1 MiB groups with 24,000 real small pins. Restore exact
input group files for both arms. Run three successive compactions
without intervening edits. Measure full reports, actual allocated
blocks, copied bytes and exact signed objects after each. The narrow
test alternative skips only all-live record-only groups, retaining
every tomb, damage, sync and threshold rule for other groups. Then
retire 90% of the same records; check that both arms produce identical
reclaimed/copy numbers, group trees and signed survivor bytes. This
is a test-only policy guard; any clean selection needs race and
cross-process incremental-reload accounting.

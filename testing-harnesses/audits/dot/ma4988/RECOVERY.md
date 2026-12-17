First normal compile linked and then failed copying its normal executable
to ext4 (ENOSPC). No ordinary/race test ran in that attempt. The serial
retry keeps the identical stock engine and test inputs, verifies the
checked alternate output marker, and still puts the actual test stores
on ext4. Record an outcome only after tests run successfully. Freeze
whole queue controller and each stage launcher before waiting on locks:
an earlier active controller read byte offsets from a script being revised.

The second alternate build also ended before a test and left no binary or
readable compiler output on the full ext4 volume. The third attempt's
scratch diagnostic was preserved: Go's linker could not map its output
while both mounts were full. This is distinct from the original ext4
final-copy failure. Retry the same pinned source/tests with ordinary
debug symbols stripped (race already uses that flag) after verified
serial cache/closed-panel recovery. Keep the exact test stores on ext4.
No workload result has been obtained from the failed links.

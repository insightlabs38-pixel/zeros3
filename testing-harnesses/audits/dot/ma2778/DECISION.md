# Compare seal rows without allocating a second complete roster

Preserve the original second physical read of the trailer and
seal and its full checksums and validation. During Verify, exact
seal entries are needed only to compare with the intact scan's
entries. Use the same parser but validate row count/contents
while streaming, rather than allocate another copy. Other seal
consumers still get the complete decoded list. No CRC shortcut,
dependence on concurrent-write timing or skip of obsolete frames.

Test stock, existing extent reuse, streaming comparison and both
on the frozen actual default-width history plus libarchive. Require
all report and file digests equal. Separately match stock comparisons
on valid sealed files against the exact in-memory roster, a shorter
roster and an alternate in-memory location. No disk file is changed
in these comparison controls. Promote only meaningful end-to-end
savings with no sustained light-control penalty.

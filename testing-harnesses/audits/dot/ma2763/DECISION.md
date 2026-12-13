# Avoid rereading an indexed append prefix

An independent shared reader currently rereads bytes zero through the
new file end when an active group grows, then scans only from its
last valid frame. Preserve the full path for a shrink; if the file
grows, read from the last valid offset (not the last observed size,
which can include a partial append). Maintain absolute positions and
damage offsets. New file, reload and compaction paths stay unchanged.

Record incremental bytes and Go allocations during the actual refresh
only. The writer publishes ordinary valid authority frames to the
same store with separate read handles. Compare alternating runs in
a 1 MiB target with single frames and wide batches and in a 64 KiB
control. Require exact new, reopened, absolute location and group
file bytes, and a real seal/new-group crossing where the workload
has one. This is diagnostic instrumentation, not the published
engine patch. Separate installed race/crash analysis if it wins.

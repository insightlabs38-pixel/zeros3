# MA2960 · Retain a bounded prefix before falling back to exact rereads

MA2958 found a large win under a tight Go budget and a real penalty
when headroom was plentiful. Test a middle arm that owns up to 8 MiB
of the initial validated raw prefix, then retains only exact hashes
for the rest. The existing direct writer emits both in original
order. Release each retained reference when passed to the writer.
No temporary files, extra syncs, different group cuts or early
legacy unlinks. Compare against both native extremes at the
same 64 MiB and 3 GiB limits, and include a small 512-record
fixture that fits completely in the retained prefix. Budget is
a charge for payload and slice headers, not a memory/RSS ceiling.
Check final ext4 footprint, full reports, record count, exact
bytes and signed reopen. This is exploratory, not a default.

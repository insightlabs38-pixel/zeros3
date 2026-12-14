# MA3081 · Bulk DELETE completion and request allocation

All 1,025 signed DELETE results matched exactly. Existing objects were
verified absent through the native store after each mutation, with
their archived versions present after reopen. Invalid, empty, oversized
and missing-bucket controls also matched.

At 1,000 keys, signal-only dropped allocation events from 22,727 to
21,728 and allocated bytes from 2.018 MB to 1.902 MB. A contiguous
request roster also removed 999 events but saved only about 19 KB
by itself. Combined allocated bytes were 1.886 MB in that lane.
Neither timing nor whole DELETE throughput is established: the
signal-only arm used more CPU in the five existing-128 samples,
despite reducing allocations; unchanged controls were noisy too.

MA3084 isolates the signal, preserving all existing request records.
MA3086 uses fresh actual roots and batches across both durability
modes to test the existing-object timing before a default recommendation.

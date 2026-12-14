# MA2974 · Native memory and scan trade-off for a full-key shard inventory

Use the LR830 schedule and preserve all 256 digest bits: only the
known shard prefix is implicit. Compare 256 ordinary Go maps
against sorted suffix rows, per-row deleted bits and a bounded
pending-write delta. Native benchmark checks membership, revival,
deletion and complete candidate counts against the map oracle;
separate GC-retained sampling from the timed scan. Include 20k
and 112k inventories, low and high churn, and A/A.

This is an isolated data-structure benchmark, not a change to the
format, on-disk candidates, verification or retirement timing.
DF92's full shard replacement remains the churn escape hatch.
Native inventory binding, process memory and scheduling under
signed service load require separate gates before a patch.

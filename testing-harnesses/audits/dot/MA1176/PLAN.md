# MA1176: tier move planning without one catalog walk per requested ID

The read-only planner sorts selected IDs, then scans all pack descriptors
once per source lookup and potentially again for its target. Compare an
index of only requested IDs and bounded source/target positions, keeping
linear fast path for small batches. Independently price the request-index
cost versus a sorted source-only path for `-all`. Exact original report
order, source/target/absent eligibility, existing-target filesystem check,
and invalid-input priority must stay put. A large catalog fixture is CPU
and allocation evidence, not migration throughput; use real packs for
native dry-run and unchanged signed-replay controls.

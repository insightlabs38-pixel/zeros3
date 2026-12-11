# MA1466: a guarded tiny preset on disjoint mixed release packs

Train frequent metadata literals only on the first 48 object manifests and exclude every staged pack overlapping that training set. The test-only fallback retains any existing automatic context first. When stock refuses, it tries a prelearned literal prefix for <=128 records and spools only the <=4 KiB rows that could change. It computes the exact record-payload difference less both dictionary copies and actual frame overhead, and requires at least a 4 KiB file-length saving before emitting the prefix.

All 12 guarded mixed-pack settings fully verified their original records. Four aligned packs saved exactly one physical 4 KiB block each (4,428–4,980 logical bytes); eight packs with rotated values or shifted metadata keys wrote the identical stock file SHA instead. Probe copies held at most 64,009 bytes across these settings. Timing was single-shot and variable; do not generalize it. The real data bodies were public release members, while metadata and sealing schedules were controlled.

This verifies the exact payoff rule on disjoint mixed packs, not how often ordinary deployments produce such small eligible packs. Every tested eligible stock arm refused its context, so an already-admitted stock control is separate. Existing pack format unchanged; no production policy or deployment configuration changed.

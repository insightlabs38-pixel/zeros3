# MA2823: standalone counted cold-carry family patch

The clean source-stamped patch retains the exact grouping measured in
[MA2821](../ma2821/README.md). The original planner is a test-only oracle
for empty batches, exact thresholds, missing and dictionary-less records,
and mixed qualifying/nonqualifying families. Candidate code does not
move records between groups or change emitted pack formats.

Seven focused groups passed normally and under race, covering native
dictionary retention/recompression, plain/preset/raw carry, logical byte
replay and tier-preserving GC. Both Linux builds passed (ARM compile-only),
producer closures stayed unchanged, and the patch reapplied with no fuzz.

This qualifies output and lifecycle behavior. MA2821's isolated 40–63%
CPU and 73–91% allocation gains are not full maintenance speedups.
[Patch](sealed-cold-carry-family-counts.patch) ·
[normal](raw/focus.log.gz) · [race](raw/race.log.gz).

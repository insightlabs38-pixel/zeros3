# MA2657: verify each borrowed canonical roster once per reply

Each signed source object retains its own identity, metadata
and logical size. Validate a shared roster's ordered digest
and length encoding once, store only its size and validity
alongside the decoded list, and require every borrowing
object to agree on its own length. Invalid cached lists
are still rejected for any reference to them. This adds no
wire field, definition of equality, or persistence.

Run A/A/B on 160 signed wide aliases with exact planner
outputs and no benchmark publication. Validate rejection
of invalid rows, unknown references and incorrect per-key
lengths. These are negotiation/validation costs, not
whole-file hashing or end-to-end replication time.

All 15 signed planning arms were exact. On 160 wide
aliases, median total process allocation during planning
was 148.1–148.3 MB for the controls and 128.2 MB with
one approval per roster. Elapsed planning was 147.6–164.4
ms vs 129.3 ms in this run. Three focused and three race
groups passed. Apply the fixed lab add-on after MA2652;
this remains conditional on choosing the shared wire
experiment.

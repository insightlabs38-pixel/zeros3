# DF117/118 read-only audit entry

Owner: ad28b485ba392d39b0d001ebfde469ff54dc1ed3.
Exact zeros3.go Git blob: b63eed58c66386e6246ed503663f5459e3a4c486.
Restore the file through the GitHub connector and verify the Git
blob before running new stages. Older stages remain on their own
DF110/111 baseline; do not substitute an upstream tree.

- [MA4364](ma4364/PLAN.md): component address and writer transcript
  with direct clipping and no useless prefetch input.
- [MA4366](ma4366/PLAN.md): immutable roster borrowing, with cold
  and warm existing declaration-map controls.
- [MA4368](ma4368/PLAN.md): fully walked but selectively materialized
  SQLite node entries without changing wire format.
- [MA4370](ma4370/PLAN.md): test the all-present replica credit case
  that regressed in the [isolated accounting trial](ma4358/README.md).
- [MA4372](ma4372/PLAN.md): cold, single-node roster lookup; check
  repeated calls and exact duplicate declared-size behavior.
- [LR1052](lr1052/README.md): bound the tradeoff between block
  manifest size and whole-block input with equal cache memory.

Use the named-stage recovery wrapper, verify exact existing
receipts and never start a duplicate. This page is audit planning
and scope; read each result before interpreting or porting a change.

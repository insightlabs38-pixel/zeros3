# MA2473: native descriptor reuse after LR739

On immutable DF84/85 integrated source, keep first-offset local scanning semantics and all verification/precondition rules. For replication and snapshot restore, borrow ordered wire rows directly from the descriptor; de-duplicate only the negotiation list and preserve [] for an empty commit. Test signed local CDC sync, v1 and bulk relay, empty objects, duplicate transfer accounting, restore and concurrent mutation checks. The patch targets only the fixed input source and does not alter protocol, file format, or origin checksum validation. Standalone signed/race evidence only.

## Result
The clean independent patch reapplied with zero fuzz to the same exact candidate 2b52f052686aa94f43ffad4979bd55890b1948b2. All 11 signed/transfer focus tests and three native race cases passed; bulk, ordinary and empty replication, restore, duplicate accounting, resumable sync and local mutation controls stayed exact. The planner CPU/allocation evidence is LR739. No whole transfer latency or integrated branch result implied.

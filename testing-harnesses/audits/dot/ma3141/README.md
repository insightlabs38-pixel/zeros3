# MA3141 — standalone bounded scrub-repair inventory binding

Exact DF95/96 owner engine `f116e8feb7e5f94ae39034b7d017d6f2b774aee7`;
restamped candidate `9e2eddcf6867b8d02b09f075c3bdb360ceadab9f`.
Keep the existing validated sealed inventory enumeration and exact requested
pack names, but build the lookup only for pack IDs named by the report.
Unrequested files are no longer entered into a second full-size map or given
temporary composite IDs. Inventory validation, tier order and duplicate
behavior remain unchanged.

The 32,768-entry roster with 128 retained packs used 7.91 MB vs 32,768 B
allocated per binding, in both ordinary and race variants. This is the
binding kernel, not peak heap or whole-repair latency. The source roster is
still fully enumerated and is not covered by the allocation claim.

Eight top-level ordinary and race groups each, including eight exact
bindings, signed targeted repair, physical publish interruption and
resume, recoding, and producer identity. Exact zero-fuzz patch reapply
and static Linux amd64/arm64 builds passed. No read or write format changes.
Use this standalone patch on the exact owner; independent from MA3134 and
from the unselected MA3133/3143 donor retention experiments.

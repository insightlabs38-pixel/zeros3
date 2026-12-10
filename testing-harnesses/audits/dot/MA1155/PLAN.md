# MA1155: legacy JSON replay residual allocations after DF69

DF69's compact binary decoder can hand the previous archived record back by value and build the namespace key without a separate copy of the object key. Legacy JSON fast replay still constructs a heap predecessor and then creates the namespace key. Screen these two opportunities separately, preserving the old scanner, accepted fields, and the encoding/json fallback.

Use archived-overwrite, no-previous and quoted-key JSON cases from the native journal structs. Check exact semantic values, nullable predecessor and joined namespace key, then measure independent 4-arm parse work and transient allocation with both memory snapshots taken. Compatible parser-only results are not full journal reopen or a disk-format change. Advance only viable modes to actual persisted legacy replay; modern compact binary remains unchanged.

# MA1180: exact binary-throughout tier status

Independent artifact for DF69/70 `08fcb4bc81baa544ca6de6cd497847a66afe47a3`.
The read-only CLI reaches the same authoritative scan and hands native
live digests directly to the pack summary. Loose files are counted
without classifying liveness because status prints totals only.
Hand-constructed legacy results still use the original compatible
fallback. No write, deployment, tier policy or output-format change.

Normal/race compares byte-identical JSON and human reports against the
original on both real release-derived stores, including loose data,
hot and warm packs after reopen. Both current scan forms
and the legacy receipt agree. Six signed response checks and both
deep store verifies per lane, plus original move/reopen and adopt-target
tests. Producer keys unchanged and exact zero-fuzz reapplication.
[MA1177](../MA1177/RESULT.md) owns the paired timing/allocations, not this
qualification. Keep independent of MA1179 planner and MA1181 copy reuse.

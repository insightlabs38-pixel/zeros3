# MA4672 complete: exact ordered membership during interrupted restore

Standalone DF119/120 patch pinned to `4b7e0994261e6f816ebd23e873824d4ab6fb2f01`.
For an existing resume checkpoint only, carry the validated paths in parser
order and consume them alongside the scratch-tree walk. No fresh restore,
retained artifact, signed inventory, ownership or removal policy change.
The [MA4658 control](../ma4658/README.md) observed identical decisions
on 387 filesystem entries and 8,261 expected names; allocator results
were isolated, and walk timing was effectively flat.

Nine focused groups independently passed normally and under race, including
signed restore, malformed artifacts, linked repair, capture and crash cases.
Both Linux builds and precise forward/reverse comparisons passed. Do not
apply this producer stamp on top of another standalone stamped patch.

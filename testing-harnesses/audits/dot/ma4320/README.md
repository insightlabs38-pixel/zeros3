# MA4320: cheaper monotone namespace seek, independent of manifest batching

Four fully signed arms: stock, cursor-string reuse, monotone
same-page/source reuse, both. Four delimiter group sizes, overlay
alone and checkpoint plus fresh overlay. Three first/continuation
pairs per timing arm, five rotated rounds. All exact XML/cursors
and both incumbent delimiter controls pass (160 ordinary and 32
race measurements). No change to manifest load behavior.

The seek factor lowered total allocated bytes 930→837 kB for
nine-member groups after checkpoint, 973→877 kB at 19 members,
and 973→930 kB at 128. All five pairs improved in each. Four
members never reach the seek and stayed unchanged. Independently
retaining owned cursor strings saved only about 3 kB per arm.
CPU medians were mixed, including a cross-page 128-member loss
on checkpoint with the seek alone. Keep the factors separate;
one narrow clean low-allocation candidate, not a speed claim.

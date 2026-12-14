# MA3132 · Bounded diagnostic-to-inventory binding

Scrub repair eagerly builds a keyed copy of every inventory entry
before examining which reported packs can be repaired. Build a small
target table from canonical repair requests, then bind matching names
from the same inventoried entries. Keep the inventory, remote registration,
generation lease and byte verification unchanged. Preserve all unresolved
reports and ordering. This is not a change to the scrub sweep or repair
policy.

Compare exact bindings on mixed-tier 128 and 32K-pack rosters and
0/1/16/256 reports, including unresolved and cross-tier shared names.
Use the unchanged native FB07 repair, DEFLATE and publication-cut
tests afterward. Report roster-kernel allocations apart from full I/O.

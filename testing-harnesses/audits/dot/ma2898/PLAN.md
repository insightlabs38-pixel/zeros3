# MA2898 — Record decode allocation at the grouped-read boundary

A normal DF91 pin record commonly has a single piece. The decoder
allocates a separate returned record and piece slice. Compare
co-allocating the one-piece pin with its returned record, reserving
larger already-validated piece slices, and both. Preserve all
length/checksum/form decisions and independent ownership; never
borrow from the record input. The ordinary decode path remains
unchanged outside the measured arms.

Measure real pin payloads extracted from the ext4 authority fixture,
with 64- and 512-piece canonical controls. Require exact typed fields
and exact re-encoded bytes, including no alias across returned
records. This phase measures decoding, not whole signed GET.

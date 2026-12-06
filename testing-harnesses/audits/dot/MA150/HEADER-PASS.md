# Independent second screen: unused citation reads

The blocked-table construction loop verifies the complete table. The
earlier loop reads just the header to decide whether a stored dictionary's
body must accompany it. For packs containing neither eligible dictionary
codec there is no possible selected record, so skip that preliminary
citation walk only. The full pack proof and validation pass retain every
read indispensable to payload provenance. Dictionary-bearing packs
behave as before. Losing a preliminary read cannot weaken refusal when its
underlying blocked record or whole-pack identity is invalid.

Separate from heap ablations; compare file-backed constructor timing,
number of local ReadAt calls/bytes and unchanged wire with varying
alignment. Preserve the versions with/without this arm as controls.

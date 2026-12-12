# MA2009: compact exact projection of a validated remote read index

Keep the original immutable wire blob and an integer payload-start
array, instead of duplicating a slice header, kind and record offset
for every parsed row. Lookups still binary-search exact record
offsets and return the same payload range and slice capacity.
The wire format, digest check, layout validation and index cache
charge are unchanged. Integer starts preserve the old index size
domain rather than introducing the uint32 limit of the LR640 probe.

Exact output was checked against the archived stock parser on
normal offloaded packs. Eight focused checks and seven race
checks passed, including raw and blocked signed-range replay,
disk cache restart, native cited dictionaries, and bundle retention.
Both Linux builds passed, with zero-fuzz patch application and
original producer signature values. Engine Git blob: `79f583b85a7c4b5c44c4ff6b92d6d6685a7b3364`.
[LR640](../LR640/) measures the prototype representation; the
clean integer implementation is profiled separately.

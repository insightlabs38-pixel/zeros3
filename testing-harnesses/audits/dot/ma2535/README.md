# MA2535: avoid repeated roster coding without changing response bytes

Start from the already faster typed JSON assembly. Keep the preceding
encoded roster only within the response, reuse it only after exact
ordered digest-and-length equality, and splice only from the known
typed JSON shape. Compare an unconditional large-row variant with one
activated by sampled adjacent duplicates. Validate all output bytes,
including escape and missing-row cases. This is a release-derived codec
test, not a new protocol, never accepts raw row bodies, and does not
reduce transmitted bytes on its own.

Result: all 60 measures preserved exact response bytes. The guarded
variant helped contiguous repeated rows but not alternating or tiny
lanes. The unconditional encoder retained additional allocations for
distinct rows. Leave this as experimental code, not a selected
general improvement or transport replacement.

# Bound metadata decode allocations during group verification

The verifier validates every authority record but only consumes the
decoded digest, so it need not reserve a fresh record and piece
slice for every frame. Reuse an inspect-only destination and keep
at most 1,024 pieces of capacity; normal cache/resolver callers
still own their decoded records. Reset form, root and all other
fields across calls. Retain the original parser, CRC, bounds,
cross-reference and layout checks. Do not skip obsolete frames.

Four independent arms: stock, bounded extent reuse, decoder
reuse, and both. Reuse the exact MA2772 real default-width
history and MA2766 libarchive whole-store control. Check exact
reports, reconstructed payloads and group files; add a normal
pin/delta/rep mixed decode sequence against allocating results.
This diagnostic has a wrapper on the common parser; if material
in full Verify, qualify a clean patch against the exact owner.

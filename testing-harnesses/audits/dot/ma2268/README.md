# MA2268: Requalify bounded offload proofs on DF82/DF83
Stage based on `0796cc9ed88035b0f0ab2eb330faddd6a65dd936` (engine blob
`649a7525f33c60466fbab33a24e5dac106814c97`), not the old DF81 source.
Patched engine `116b8214322e1a13c46ae7602c209df9a64f0617`. Apply the included patch with zero fuzz from that
exact baseline. Do not stack on earlier MA2261/MA2252/MA2250 patches.

Carry the combined bounded 4 MiB singletons and small groups, and direct
raw-record proofs through the ordinary upload buffer. Exact independent
full origin readback, per-record checksums, stub promotion and the
256 KiB retention limit remain unchanged. Actual nginx, zstd and curl
histories still restore exactly after reopen and all 192 signed ranges
match; the separate upstream graph representation test covers the newer
engine context. No new whole-offload CPU or peak-memory claim; see MA2256
for the prior measured threshold effects.

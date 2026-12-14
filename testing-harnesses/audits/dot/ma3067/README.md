# MA3067 · One qualified DF94 audit patch

Apply `sealed-df94-comprehensive-audit-release.patch` once to DF94-close
`2cb714ae5c9124f409be5d433bbe2ff805f057f5`. Do not stack the individual
stamped patches or apply this on top of MA3046. The candidate is
`ecad5f59d7f6004bdf3ebc2d5498d1c2959ec3b4` (Git blob).

Includes the [MA3046 base](../ma3046/README.md) plus five independently
qualified changes: one-handle snapshot identity, same-dictionary writer
reuse, exact forward residual bound, fused multi-frame allocation
reservation, and dictionary-index simplification. The five additions
reverse byte-for-byte to the MA3046 engine before one producer stamp.
Only producer closures O and P changed from DF94-close.

All 16 selected normal and 16 selected race groups passed. Each lane
covered 36 signed archive reads, 96 abrupt-publication signed checks,
cancellation, exact snapshot errors and identity, 25 seeded streams,
3,080 forward reach controls, 12 exact frame reconstructions, five
dictionary profiles, dictionary lifecycle, portable restore, corrupt base
rejection, and DF92–DF94 regression controls. Both Linux builds passed
and the final patch applied with zero fuzz to the exact owner source.

The MA3055 inventory test patch was used only to validate; it is not in
this production patch. MA3062/MA3066 fast-run and retest receipts remain
separate. No full-suite or combined speedup claim.

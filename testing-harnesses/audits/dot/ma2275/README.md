# MA2275: Qualify the exact sparse sketch gate on DF82/DF83
Apply with zero fuzz to `0796cc9ed88035b0f0ab2eb330faddd6a65dd936`,
engine blob `649a7525f33c60466fbab33a24e5dac106814c97`. Result
`14e24aa528fc0ece7b3e7a92b9e5c2d873901e31`. One standalone alternative to MA2267; includes its
streaming and single-part paths. No option flags or on-disk changes.

Only a buffer of at least 16 KiB is sampled, at up to eight positions.
Two actual zero matches select tiling. Even after selection each
256-window tile must be all-zero over its complete 15-byte lookahead
to emit the same repeated feature once. A miss always uses the normal
exact loop. Positions and adaptive levels in the second fingerprint
stream are unchanged.

The clean patch checks native sketch values against the original on all
nine genuine SQLite images from the mixed/filled holdout. The proof
also covers mixed zero regions, tiled edges, short reads and original
release TARs and member files. MA2271 separately measured negligible
probe cost in the populated control; this is not a general claim of
whole optimizer speed or I/O eliminated. Do not stack MA2267 on top.

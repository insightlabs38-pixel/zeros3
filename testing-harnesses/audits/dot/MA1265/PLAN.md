# MA1265: compose only the qualified offload planner and single PUT paths

Combine the MA1258 exact planner (including the MA1248 sparse gate and
earlier grouped digest observer) with the independent MA1257 one-pass
single-pack buffer. Preserve separate standalone patches for either
side. Exclude request reservations, actual-charge changes, pooled
idle changes, ReaderAt bodies and multipart overlap. Require both
sides' native fixtures, existing DF22/23 lifecycle, exact standalone
and incremental reconstruction, normal/race and Linux builds. This is
composition qualification, not an additive performance claim.

# A retry is a new epoch, not replay of the failed retire list

Pinned source: the outer maintainer holds the existing maintenance lock while a pass runs. The pass always drops unswapped retirement entries and ends its mark before it returns. An explicit stage-budget failure during initial carry returns before condemnation and before its reader-lease-gated unlink phase. A later cap can be hit in several different code paths, so the display string alone is not enough to trigger an automatic retry.

A narrowly considered recovery would make a fresh mark and preserve the original writer waits, pin table, reference-damage handling, reader lease and stage cap. It would avoid placement, ordinary live repacking, recompression, layout conversion and a second expiry action, and would not loop when a genuine late carry still runs out of budget. Do not report initial and retry counts as one coherent snapshot. A manual quiet-store pass is only favorable evidence for qualifying such a change, not permission to assume a dead candidate still needs zero output.

This guard also remains separate from the co-mounted physical headroom problem: quota-clipped path probes do not reveal a portable filesystem-wide budget (LR1218), and runtime ENOSPC has not been injected here. MA4978 uses an explicit test cap and an ordinary acknowledged reuse to test the late-pinning boundary.

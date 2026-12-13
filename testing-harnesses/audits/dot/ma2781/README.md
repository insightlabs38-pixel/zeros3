# MA2781: clean streaming seal-comparison composition gate

150 exact runs, with independent streaming comparison and
streaming-plus-extent variants, exact owner, exact owner placebo
and the already tested extent-only executable. All verify report,
file/record digests, signed operations and sealed-roster controls
matched. The new code still rereads the seal and validates it.

On the 56,832-frame valid history, both saved 29.6% shallow and
34.7% deep whole-verify allocation. That is a further 17.5% and
21.1% beyond extent-only, all ten pairs. Paired history elapsed
was 0.858× shallow (9/10 lower) and 0.855× deep (10/10).
Light libarchive whole elapsed was 1.052× versus exact owner,
compared with 1.073× for placebo; signed timing was mixed.
Neither clean form triggered a preregistered gate.

This supports sealing the extent+streaming combination as an
optional memory improvement, not a universal speed claim.
The generic decoder experiment stays excluded. MA2775 remains
independently usable.

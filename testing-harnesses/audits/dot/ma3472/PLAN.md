# Exact early rejection of uneconomic LZRC frames
Profile independently from compressor reuse. Translate the existing
"saved bytes >= read price" into a tighter exclusive maximum length.
Do not change the candidate or the bytes of a successful encoding.
Keep the established cost check, reconstruction comparison and all
decoder validation after the encoder returns. Negative/NaN prices,
positive infinity, exact integer ties and nearest representable
floats are explicitly checked against the old predicate.

The range coder's output length plus its deferred byte run grows by
one per shift. The last five shifts flush that run (after each shift
only the low 24 bits are carried, then shifted by eight), so the
existing size-limit abort cannot reject a frame that would fit the
tighter bound. Confirm on real primed, relocation and unrelated
native envelopes versus several actual read policies and full decode.
Use the zero-price control to expose pure cutoff overhead; require
holdout/whole-planner evidence before recommending any patch.

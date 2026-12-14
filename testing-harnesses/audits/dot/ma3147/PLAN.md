# MA3147 · Fresh range grouping for real bundled scrub input

MA3137 measured 12 GETs for 12 offloaded member bodies whether
stored singly or in bundles. Test whether adjacent required spans
can share one signed uncached GET, preserving members' original
body bytes. Use real ZeroS3 sidecars, the existing 8 MiB cap,
and a strict inter-member gap budget. The sparse selection must
not pull an intervening unrequested body.

This is a transport experiment. Compare every delivered member
to a verified local body saved before offload. Keep the existing
full remote scrub and reopen proof; do not replace its verification
with an old receipt, skip diagnostics, or interpret the range
count as production wall-time. No scheduler or format change.

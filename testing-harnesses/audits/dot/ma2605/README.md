# MA2605: retain body-proof admission through context shutdown

DF88 defers context shutdown before it registers byte-gate
release. Deferred calls run in reverse, so another proof may
enter the budget before the previous context has joined its
prefetches. Admit before building the proof context and close
the context while its reservation is held. A test-only probe
checks actual charges at the close boundary using the real
auth-history fixture in clean and corrected arms. This proves
lifetime ordering, not a measured peak-heap reduction.

The exact final-DF88 control closed all 3 contexts after their
charge had already been released; the candidate closed all 3
with their charge still held. All verified without errors in
both arms. Exact healthy/damaged reports, whole-window proof,
and scratch-read checks passed in four focused groups; two
groups passed under race. The published patch excludes the
test-only boundary probe, which is separately reproducible.

# MA3077 · Cold same-page LIST bursts and delayed cache fills

MA3072 used varied cursors and saw identical page reads; it did not settle
many readers missing on the *same* cold page after moving the initial seek
outside Store.mu. Replay exact signed requests against a real paged namespace
with 1/4/16 callers, warmed connections and a fresh cache per burst. Compare
stock, out-of-lock capture, and the same capture with one experimental
per-target fill fence and a second cache check. Record actual checked reads
as well as latency. Cross a zero-delay lane and a deliberately injected
2 ms cold read delay; do not describe the injection as measured disk time.

This is a diagnostic for cache lookup coalescing, not a change to page
integrity, wire behavior, cache defaults, or cache comparators.

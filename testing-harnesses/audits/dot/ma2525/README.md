# MA2525: keep the idle fast path and qualify flight snapshots natively

Capture the same active streams under the existing registry lock, use the
existing immutable record rosters, then match outside the lock. Keep the
zero-flight branch in the caller and separate fixed storage into the
active-only helper. Test the exact extracted stock method against idle and
active controls, and verify controlled publication overlap and ordinary
fallback through the native signed namespace path. No change to wait
eligibility, timeout, transport, or payload checks.

Result: the idle path remained in the same range (15 ns vs 19–20 ns,
zero allocations). The tiny active case took 198 ns vs 354–380 ns;
the six-active parallel pressure control took 14.6 µs vs 24.3–26.7 µs,
with the same allocations. These are registry methods, not full relay
speed. Four focused groups passed, including real signed overlap and
fallback; both focused race groups passed. The snapshot captures the
same active boundary and continues to wait only on intersecting streams.

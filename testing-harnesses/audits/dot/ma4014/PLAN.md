# MA4014: remove the duplicate output buffer for signed ZN7 ranges

The direct range route allocates a result exactly the size of
each reader piece and copies it into the caller's already
allocated piece. Test writing authenticated, nonoverlapping
window slices into that exact target instead. Keep the public
allocating wrapper unchanged for callers and whole reads, do
not share window/cache state, and preserve the same auth checks,
coordinate clipping and EOF/zero-count mechanics. Authority only
emits a piece after the complete range operation succeeds.
Verified signed range bytes and read/window counts, regular/race;
allocation and elapsed use rotated shapes. No candidate selection
before the independent real signed ZN7 fixture is accepted.

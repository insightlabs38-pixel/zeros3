# MA3014 · One ordered walk and one set for equal object diffs

Compute ordered row equality and first divergent digest in
a single walk. If rows and size are exactly equal, count one
set and reuse the summed occurrence bytes; if either object
has a different known whole SHA, preserve normal identity
semantics. Descriptor fetching and error precedence did not
change.

At 16,384 rows equal unique CPU was 0.457× stock (8/8;
A/A 0.984×), repeated-equal CPU 0.711× (8/8; A/A 1.095×).
Allocation was materially unchanged. Late difference,
length-only differences, empty and disjoint control timings
tracked A/A. These are comparison-kernel timings, not
remote-client wall-time claims.

All 144 arithmetic observations, 18 comparisons of signed
libarchive descriptors, independent DF93 math and concurrent
read checks matched. MA3016 checks a smaller starting
table when many equal rows repeat one digest.

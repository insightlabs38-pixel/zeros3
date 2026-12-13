# MA2653: recover an exact fitting prefix from a local oversized commit

Source-roster compression acts on the source reply; the
later ordinary commit request can still exceed its
uncompressed cap. Model an exact prefix for that second
gate on the already-rendered local JSON. This scanner is
for self-generated control bytes with the known envelope
shape, not a parser for data received from a peer.

Compare against separately rendering rows and validating
the final truncated envelope. Exercise escaped JSON,
mixed rows, and a real 16 MiB cutoff with captured widened
source rosters. This tests an encoding primitive only; no
automatic retry, order changes, or default wire changes.

Escaped and mixed values agreed at every tested short
prefix boundary. All 18 measurement arms selected 272
objects from the 25,881,263-byte source buffer at a 16
MiB cap. The scanning arm was allocation-free at the
median versus ~18.0 MB of extra allocation for the two
rendering controls; median time was 25.3 vs 27.6–28.4 ms.
These figures cover the after-overflow sizing helper only.

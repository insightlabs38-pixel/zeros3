# MA3708: shared ZIP predictor pool held

Moving the tiny predictor table into the existing scratch pool avoided 28 full
clears in the SQLGlot whole-object trace. Median allocation fell from 22.107
to 21.731 MB against the better of two stock arms, but candidate elapsed
beat both stocks in only two of five pairs. Pydantic's four eligible units
avoided three median clears, with allocations effectively unchanged and
one elapsed win in five pairs. Interior allocation fell on SQLGlot
(6.772 to 6.379 MB), without a consistent elapsed win. Not a default change.

Native ordinary and race runs matched actual compressed bytes in whole and
interior ranges, including STORED and learned lane integrity controls.
These are replay-path prices, not signed HTTP or cold-device timing.

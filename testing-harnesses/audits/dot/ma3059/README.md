# MA3059 · Exact dictionary-index gains transfer to whole frame encoding

The combined drop-common/lazy-filter arm matched all 15 dictionary
choice and envelope comparisons on the new release holdout fixture.
Compared with stock whole-frame encode, the repeated case used 47%
less CPU in the paired median (six of seven pairs); the mixed case
used 9% less with wider variance. Mostly unique was not reliably
faster. In both gram-free shapes, allocation fell by about 2 MiB
per encode in every pair. The remaining shapes did not show a
repeatable allocation penalty.

This measures the optional dictionary encoder and controlled release
inputs, not a whole optimizer run. MA3064 qualifies the no-toggle
patch independently of dictionary-writer reuse.

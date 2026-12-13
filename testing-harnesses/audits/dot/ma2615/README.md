# MA2615: seal the final-DF88 correctness bundle

Compose the four independently verified conditions: lost
directory replies and captured-source recovery (MA2601), large
signed HEAD response semantics (MA2602), proof-context budget
lifetime (MA2605), and prospective whole-proof group admission
(MA2607). Deliberately leave out optional descriptor wire changes,
speculative staging thresholds and scanner experiments. Regenerate
source map and producer identity, require exact zero-fuzz
reapplication, run interaction/race checks and both Linux builds.
This is a single audit artifact, not a branch update to research/next.

Zero-fuzz reapplication recreated the exact sealed engine.
The source-map and source stamp were regenerated with every
producer closure sum unchanged. Twelve focused checks
(including producer identity), six race groups and CGO-free
Linux amd64/arm64 builds passed. The scoped coverage does
not replace DF88's full validation lanes for a later merge.

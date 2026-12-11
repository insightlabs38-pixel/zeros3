# MA1174: clean byte-identical small-record COVER work

Independent same-format candidate for integrated DF69/70
`08fcb4bc81baa544ca6de6cd497847a66afe47a3`, source blob
`a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3`.
It lazily owns one COVER workspace per small-record maintenance
compressor, reinitializing counts between packs. The fixed tables and
concatenation are bounded to 5 MiB and dropped with the compressor.
Larger cold dictionaries use the original path. No selected dictionary
size, encoder choice, source/replacement validation or wire change.

The clean qualifier matched reference COVER output through eight
real grow/shrink cases including the above-size fallback. It checks
actual multi-pack compression of curl source, mixed nginx/zlib and
size-matched random files, repeatable pack IDs, and 48 exact signed
responses and all deep checks per normal/race lane. Source producer
keys are unchanged and zero-fuzz patch reapplication was byte-exact.
This is not a new speed claim; [MA1172](../MA1172/RESULT.md) measures
allocation separately. Keep MA1173 independent rather than stacking.

All seven test groups passed in both lanes. Portable builds are tracked
under MA1175, with no arm64 execution claim.

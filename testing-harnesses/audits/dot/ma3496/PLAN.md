# Clean count-only pricing candidate, no ranking trial stacked
Precisely replace scalar pricing with the engine's current exact
count helper in ordinary migration, and retain raw length when
PriceCurrentStorage was already bypassing the writer. Remove only
the no-longer-consumed migration price compressor argument;
other pack writers and optimizer graph paths are untouched.
Qualify clean against DF104/105 exactly, with applied/reopened
signed reads for both policies, cache reuse/corruption refusal,
known LZRC and producer identity. Delay selection until the
position-balanced whole comparison knows where counting wins.

The real migration piece ceiling is 32 KiB. Add direct raw,
half-repeat and strongly repetitive controls at that boundary
and one byte below it. Interpret MA3492's 64/256 KiB scalar
controls as stress, not a production migration input distribution.

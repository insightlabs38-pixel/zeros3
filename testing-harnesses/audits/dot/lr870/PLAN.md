# LR870 · Native lookup cost of arena and anchor-relative keys

LR868 found 48–51% fewer encoded key bytes than a flat arena for an
eight-row anchor on actual release tree names. Check whether Go lookup
can compare the anchor prefix and suffix directly without concatenating.
Compare stock sorted strings, a single string arena plus 32-bit offsets,
eight-row anchor with identical offsets, and the same-stock control.
Validate hit/miss and insertion rank for real tar members and for opaque
bytes, before timing. Use identical shuffled probes and alternate six
arm orders. Count modeled live key representation bytes separately from
Go allocations during lookup. This is an isolated native index, not a
signed restore or process RSS result. Do not change snapshot encoding.

# LR93: bounded COVER training workspace, exactness versus sampling

Start from selected MA155 only after race and build. Read the COVER paper
and recent primary work on approximate LZ text precompression,
symbol-table overhead and modern small-record compression. Reproduce the
qualitative mechanism under native LZRC instead of treating paper
compression ratios as transferable.

Measure the exact trainer first: on budgets above 32 KiB its two dense
2^22 uint16 arrays cost 16 MiB independent of occupancy. Try compact
exact counters for up to 255 input records (preserve >255 occurrences
inside a segment using bounded exact overflow), an exact sparse/dense
control, and an approximate offset subsample with independent holdouts.
Include repetitive and high-occupancy extremes, 32 KiB threshold,
sub-1 KiB refusal, and 255/256 record transitions. Native selection
prices real candidate streams with both copies; assess actual staged
bytes and random access. Keep compression or reader format unchanged.

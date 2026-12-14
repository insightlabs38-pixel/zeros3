# MA3061 · Test the two-column exact index rather than interleaved cells

Advance LR844's hot offset/low tag column and exact high tag column.
Preserve insertion order, tag quotas, exact emitted copy programs
and cache charge. Touch the hot column first. Keep all ReaderAt and
wide-recycle paths unchanged. Compare actual build/lookup against
A/A and the previous geometry. Require 20% build-allocation savings
and no repeatable >5% lookup slowdown across release and edit arms.

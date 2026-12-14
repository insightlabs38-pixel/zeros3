# MA3123 · Compact first-pass nonzero-locality warm programs

On DF95/96-close, the second warm pass compacts predicted nonzero
locality trials, but the first retains full matcher operations until
targets consume them. Try the existing pointer-free representation in
first-pass nonzero slots only. Match once, reserve compact bytes
before retaining them, and rematch on refusal. Preserve locality-zero
program, estimate and shortlist behavior. Keep the original
second-pass policy. Check the compact-only lookup and cleanup when
the requested locality list excludes zero.

Measure charged retained descriptor bytes explicitly, not as heap or
RSS. Compare exact native option graphs, real stored output and
reopened archive content, including a deliberately tiny cap and
multiple locality lists. Collect total allocation and warm CPU
separately: compacting may trade live memory for expansion work.

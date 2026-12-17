# MA5004 ordinary: larger engine holdout reproduces repeated no-op staging

On the pristine owner, each arm started with 96 real precompressed packs
and exact signed bodies. Three explicit one-source epochs reported
13,474 total writer bytes; all 96 pack IDs, file count and 786,432
allocated bytes were unchanged. Three eight-source epochs reduced
96→75 pack files and 786,432→700,416 allocated bytes. All 96 signed
bodies in each arm were exact on reopen; deep verification passed.
Race remains pending, and writer counters are not physical device I/O.
This generalizes the small MA5006 fixture to a different corpus scale,
not to an unconditional skip of every optional source.

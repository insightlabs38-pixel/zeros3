# Actual proof-derived executable restart reference0, conditional
Exact native DF231 build/panel0. Three actual installed Go ELF canonical representations; full original inverse code region proof, exact observed rewrite span set reproduces stock64KiB restart table, complete original native SHA. Actual prior-code lookback and final clipping preserved for all4/16/32/64KiB point directories,256 random +256 clustered4KiB reads per arm.

| Fixture | Cold derive body / local CPU-wall | 64KiB point bytes →4KiB | Random body read64→4KiB | Clustered body64→4KiB |
|---|---:|---:|---:|---:|
| gofmt |1.346MB /14ms|25→333|10.062→1.562MB|5.392→1.510MB|
| link |3.325MB /29ms|55→819|9.036→1.614MB|5.132→1.461MB|
| go |7.872MB /66ms|125→1,927|9.067→1.563MB|5.392→1.477MB|

16KiB point dirs87/208/486B, random body3.098/3.138/3.086MB. Metadata extremely small; transient full derive cost breaks even by logical input at about41/115/269 random queries for4KiB, more for clustered depending on mode. Actual largest go cold derivation plus 256 random queries is still more input than stock; no unconditional cache or new schema. A versioned persisted finer table can avoid cold derive, but requires native producer/reader compatibility, representation policy accounting and exact blocked restore; next research can test explicit forward format without changing existing default. No physical GET/elapsed generalization.

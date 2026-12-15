# LR934: how much does denser exact ZIP restart state buy?

Shavidze's September 2026 [granularity preprint](https://arxiv.org/html/2609.16731v1)
separates independent-block density from lookup cost. Its
blocks/format/corpus differ from ours. Instead keep DF107's
actual exact encoder/recipe and hold the archive fixed; vary
only which already verified positions may start a read.

[Authenticated restart checkpoints](https://doi.org/10.3390/rs18244311)
(2026, §§6.3–6.7) explicitly prices fetched bytes and optional
restart state on scientific rasters. Those percentages do not
transfer to compressed ZIP members. [Rapidgzip](https://arxiv.org/html/2308.08955)
(HPDC 2023, §§3.1,4.7) gives the older seek, state and reader
cache comparison; it returns decompressed rather than original
compressed bytes.

Use public Pydantic Core binary and SQLGlot source wheels with
exact PyPI SHA-256. Test real ZeroS3 structural representations,
retaining every verified index entry and sampling eligible
restart positions at strides 2,4,8. Test an independent
byte-aligned exact-start arm and two stock controls. Include
real reads around starts and uninformed scatter, keeping
original compressed bytes exact. Record stored index size
and hypothetical re-delta-coded costs separately from actual
unchanged pack bytes; trace decoded units, semantic bytes,
regenerated compressed bytes and ordinary/race exactness.
Do not recommend a persisted format or carry authors' ratios
into ZeroS3 based on two wheels.

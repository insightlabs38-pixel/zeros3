# MA4380: scoped SQLite entries and clipped page body, one clean patch

Recompose the two factors from pristine DF117/118 with one source
stamp; do not stack MA4374 and an experimental diff. Every index
record is still walked and validated, every selected body read is
authenticated, and whole/header reads keep incumbent behavior.

Both ordinary and race: 6,450 exact node entry windows, 140 signed
structural ranges from a genuine SQLite object, and exact whole
GET. Linux amd64/arm64 builds and byte-exact forward/inverse pass.
A postcheck filename typo was corrected against the existing
verified binaries and logs; no completed test phase rerun.
Individual MA4364/MA4368 allocation measurements are not additive
and no combined timing or physical I/O improvement is claimed.

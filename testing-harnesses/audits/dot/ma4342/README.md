# MA4342: normalized lexical prefix reduces directory discovery CPU

Real local directory with 1,025 ordinary files, two symlinks and
one FIFO over many directories. Exact incumbent paths/skips and
errors for absolute/relative/dot roots, trailing slash, explicit
parent normalization, symlink root and missing root. Normal and
race both pass. Existing depth-first order is unchanged.

Three walks per arm, six rotated rounds, warm filesystem:
stock process CPU 10.27 ms; skip directory-relative work alone
9.92 ms (3/6 wins); normalized prefix and platform fallback
7.03 ms (6/6); both 7.10 ms (5/6). Prefix-only wall median
9.44 → 6.74 ms, 6/6. Total allocation essentially unchanged.
This is discovery only, not signed upload speed. MA4356
isolates the stronger prefix-only factor in a clean patch.

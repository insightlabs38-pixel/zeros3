# MA3684: qualified historical lookup with a tiny-chain guard

Current-owner DF106/107 patch. A persisted encoded count
under four uses the original decoder. Larger rows retain
the validated selective version decoder; only the requested
version is materialized. Existing overlay precedence, the
absence contract, error strings, signed responses, and
journal/storage formats are retained.

Each native lane compared 720 real lookup results over
widths 1, 2, 3, 4, 5, 8, 64, 512 and 2,048; checked nine
reopened restore bodies, five exact signed retained version
descriptors and one signed miss. The existing 673 benign
encoding/legacy timestamp comparisons still match. Eight
ordinary and seven race groups, producer verification, both
Linux targets, and exact forward/inverse application passed.

MA3666's direct timings established the small-row tradeoff.
This stage qualifies the conservative guard; it is not a
new full request performance or whole-restore timing claim.

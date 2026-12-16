# MA4204: authentic typed Parquet files whose footers exceed 64KiB

LR1010 uses real donated detached footers to expose a suffix alignment
gain, without measuring signed storage service. This factor uses full
pinned DuckDB files with 136,125 / 178,748-byte footers (192/768 leaves,
multiple real row groups). Stock and minimal inline trailer controls,
then genuinely external end-aligned 16KiB and 64KiB body frames.
Preserve one 8B inline trailer, identical signed 4/8/16/32/64KiB suffixes,
the rest of the footer, typed page and whole bytes. Report authenticated
recipe-plus-data source use and actual store allocation. This is
a wider holdout, not a prescription to change all Parquet storage.

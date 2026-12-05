# MA72 phase A: verified splice table and range waste

All five authentic archive fixtures (nested tar, Snappy, zstd and LZ4 Parquet,
LZ4 SST) and the COPY-dense control reconstruct exactly. Their target and
native representation digests match isolated variants. At Snappy Parquet
boundary 1 the same 128-byte result and one positioned call went from
131,072 to 10,003 logical deep-stream bytes; boundary 3 went to 1,741 B.
Whole compressed page replay and its original size/proof remain required.
The limited window retains original exact-read fallback.

A 32,768-segment cold table split into 4 KiB pieces allocated about
12.68 MB baseline and 2.68 MB after sizing the segment array from validated
input geometry. Table adoption, request-local COPY scratch, constructor
copying and page writer experiments are isolated; native B10 qualification
and narrow failure controls remain underway.

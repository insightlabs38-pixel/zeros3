# MA1046: qualified bounded window table sizing

Clean independent patch against integrated DF65/66 097a411. Size the reader's three arrays after validating table CRC and proving enough encoded row bytes; pack the two arrays of offsets behind bounded, non-overlapping slices. Allocate the writer's exact trailer-table capacity. Do not enable the stride lookup experiment.

- Exact bytes and reader results versus original source, including empty tables, irregular frame widths, varint boundaries and 32,768 rows.
- Five focused and three race-enabled checks passed, including archive migration, window lifecycle, and exact dry allocation vs publication. Standalone Linux amd64 and arm64 builds passed.
- MA1043 leaf measurements: 4,096 rows opened with 1.18→0.46 MB allocated and written with 0.69→0.16 MB allocated. There is no observed format or proof behavior change and no claim about broad store speed. This audit artifact has not been merged into production.

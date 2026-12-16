# LR1002: isolate the Parquet trailer before splitting the entire footer

[Parquet's format](https://parquet.apache.org/docs/file-format/) and
[Arrow Rust's actual metadata reader](https://apache.googlesource.com/arrow-rs/+/07ec038b6ab704e25f29c96963222406577c8806/parquet/src/file/metadata/reader.rs)
motivate testing 8-byte trailer + body separately from suffix prefetch.
No mix prevalence claim. 36 real footer archive trials (two wide DuckDB,
four narrow writer controls), reopened table, every reported `pread`
range and reconstructed footer byte exact. These are standalone zlib
component charges, not the ZeroS3 wire format, server latency or disk reads.
Run `python3 lr1002/experiment.py lr1002 ma4162 ma4110`.

The real wide footers are **61,230 and 61,359 B**, not over 64 KiB. This
corrects MA4176's prospective minimum and makes 64KiB fixed an identity
control on both. The standalone suffix model clips to the footer; native
64KiB suffixes also touch the previous span and must be measured separately.

Both wide standalone footer payloads compress to ~18.8/15.5KB. With a
cold fetch on each 8-byte-trailer/body phase, whole framing reads that
payload twice. Inline trailer reads it once (0 then 18.8/15.5KB);
allocated ext4 unchanged. With retained verified frames between phases,
whole framing already reads only once. Standalone 16KiB start-aligned
chunks lower the first probe to 3.8/3.4KB but increase whole-prefetch
reads to four calls and slightly more compressed bytes. End alignment
reduces redundant boundary reads for some larger suffixes but is worse
for these tiny probes, since the last full frame contains more data.

Prioritize the minimal genuine trailer layout in native MA4176; hold
generic chunking until the signed suffix, body and page controls settle.

# F52 frozen plan (written before any held-out byte was fetched)

Pin research/next d1a28c22c (engine ca04c184). Candidate: patches/0001 (page-chain cuts). Dev data only so far:
NYC TLC yellow 2024-04/05/06 (vmozzon/yellow_tripdata, SHA-256 in raw/inputs.txt).

## Arms
- pin: zeros3 built from d1a28c22c. cand: pin + 0001. cand-off: cand with ZEROS3_INGEST_ABLATE=nopagecut (same binary, plain CDC).
- Readers: pyarrow 27 (C++ S3 client, pre_buffer on and off), DuckDB 2.0.1 over fsspec/s3fs; for the array control h5py 3.16
  over s3fs and zarr 3.5 over a kerchunk reference catalog. Control store: the same files read locally by pyarrow.

## Hypotheses and scoring (numbers are reported whatever they show; no threshold makes a result)
- H1 projections: exact column projections made by compose are equal to the source columns through pyarrow and DuckDB;
  the candidate stores far fewer new bytes than the pin (dev: 0.58 vs 35.4 MB for 63 projections).
- H2 rewrites by one writer (column added, dropped, reordered; row groups reordered; rows appended): the candidate stores
  fewer new bytes than the pin.
- H3 reads: selective and full-scan queries cost the server no more CPU or file reads than the pin beyond the A/A spread.
- H4 ingest: PUT CPU within the A/A spread; multipart completion re-reads parts (it already does) and may rewrite chunks of
  part 1 (cost measured); chunk count and manifest bytes rise (measured).
- H5 controls: non-Parquet bodies (random, HDF5) are chunked exactly as by the pin; crafted Parquet stays within the cut budget.
- H6 compatibility: the pin opens a candidate store and reads every object exactly (verify -deep clean); the reverse too.

## Held-out (named before download; not inspected)
- ho-tlc: koorukuroo/yellow_tripdata yellow_tripdata_2025-01.parquet, yellow_tripdata_2025-02.parquet,
  green_tripdata_2025-01.parquet, green_tripdata_2025-02.parquet (authentic, the TLC producer; green files are small).
- ho-writers (labeled generated rewrites of ho-tlc 2025-01 values): DuckDB 2.0.1 COPY ... (FORMAT parquet) defaults;
  pyarrow 27 with write_page_index=True, data_page_size=64 KiB, row_group_size=500,000. H2 rewrites use these writers.
- ho-array control: an HDF5/NetCDF4-style file written by h5py (chunked, gzip) from authentic ERA5 values of nmasi/era5.
- Adverse controls: random bytes; a crafted PAR1 stream of empty structs and empty pages (unit test); columns shifted by
  rewrites; dense full scans; no-reuse (unrelated files).

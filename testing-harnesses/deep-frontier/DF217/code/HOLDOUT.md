# DF217 held-out plan (written and committed before the held-out data were fetched)

Engine: the candidate as committed with this file. Pin: research/next 3d9d7c5f (objects written by zarr-python 3.5 over S3, the way a user
keeps versions of a Zarr array in ZeroS3 there). One server per run on a fresh store, loopback, this host (4 vCPU). Development used only
GOES-16 ABI L2 CMIPC band 1 of 2024-06-28 18:01-18:11 and synthetic arrays.

## Sets
- H1: ERA5 2m_temperature from the ARCO archive (gs://gcp-public-data-arco-era5, ar/full_37-1h-0p25deg-chunk-1.zarr-v3, Zarr 2 with
  blosc), 24 hourly fields of one day of 2020 (t, 721, 1440) float32, read once with zarr-python and kept as numpy.
- H2: GOES-18 ABI L2 CMIPC band 8 (water vapour), three consecutive scans of one hour, int16 as packed in the file.

## Steps (both ways; Zarr 3, zstd level 0, shards with inner chunks, fill as the source says)
1. the first version (H1: hours 0-11; H2: scan 1); 2. a sparse correction (H1: a 40x40 box at three hours; H2: 100x100);
3. growth (H1: hours 12-23 appended, the shape grows; H2: scan 2 replaces scan 1, dense); 4. a rechunk that keeps the unit
(other shards) and, for H1, one that does not (map chunks to time-series chunks); 5. three levels (mean over the two spatial axes);
6. a sparse edit, then the levels again; 7. a first useful slice by a new zarr-python client: H1 a map at one hour and the series
of one point, H2 a 256x256 box.

## Expectations
1. Sparse edits store at most 0.5 of the objects way.
2. A rechunk that keeps the inner unit stores at most 0.05 of the objects way; one that changes it at most 1.1 (no gain claimed).
3. The first version stores at most 1.05 of the objects way.
4. Levels again after a sparse edit store at most 0.6 of the objects way, in no more wall time.
5. Every version, read by zarr-python and TensorStore from the generation's S3 name, equals the numpy model; check -digest equals numpy's.
6. The first useful slices take at most 1.2 of the objects way's time.
7. Growth (H1 step 3) stores at most 1.1 of the objects way.
Any that is missed is reported as missed.

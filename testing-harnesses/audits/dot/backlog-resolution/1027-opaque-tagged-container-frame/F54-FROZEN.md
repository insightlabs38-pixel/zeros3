# F54 frozen held-out plan (written 2026-12-24T13:31Z, before any held-out byte was opened)

Candidate: local branch f54-cand 3043a7f3c on research/next d1a28c22c (engine blob 1610e3d7); binary sha256 f8015eb0
(pin build 9277dd76), both CGO_ENABLED=0 go1.27.5, built 13:30:05Z. Nothing in the candidate changes after this file.

## Held-out sets (named here from repository listings; fetched after this commit)
- H-las: laspy/laspy b4e14088 tests/data simple1_4.las, file_with_both_wkt_and_geotiff_vlrs.las, vegetation_1_3.las,
  simple1_3.las (LAS from other writers than PDAL's).
- H-fits: astropy/astropy-data 268364ef tutorials/FITS-tables/chandra_events.fits (X-ray event list),
  timeseries/hlsp_tess-data-alerts_tess_phot_00025155310-s01_tess_v1_lc.fits, timeseries/kplr010666592-2009131110544_slc.fits
  (light curves): FITS binary tables, big endian.
- H-pcd: PointCloudLibrary/data 5c26bdd0 biwi_face_database/model.pcd, terrain/CSite1_orig-utm.pcd,
  terrain/FSite5_orig-utm.pcd, terrain/samp11-utm.pcd. ASCII ones count as text controls, binary ones as tables.
- H-segy: equinor/segyio 4b914fff python/tutorials/viking_small.segy, test-data/f3.sgy, test-data/long.sgy.
- Controls: astropy-data tutorials/FITS-images/HorseHead.fits (an image: an array) and photometry/spitzer_example_catalog.xml (text).
- Each file is used whole, or its first 16 MB when longer. The astropy-data and laspy blobs were fetched into partial clones by a
  size listing (git ls-tree -l) before this plan; none was opened or measured.

## Hypotheses and scoring (no thresholds decide adoption; the numbers are reported as they come)
1. Tables of fixed rows with fields of mixed widths (H-las, H-fits, binary H-pcd, the trace headers of H-segy) store fewer
   bytes in hot packs with row records than the pin's pack writer, per family: stored/logical of every CDC record (record panel,
   code/f54panel_test.go.txt), exact decode of every row record.
2. Controls and arrays (image, text, trace samples) stay within 1% of the pin and their encode CPU within +15%.
3. Whole stores over S3 (put, online maintenance, quiet passes) allocate less where 1 holds; every object reads back exact;
   `verify -deep` clean; first-read and range p50/p95 reported, CPU and peak RSS of maintenance reported.
4. Compatibility: the candidate reads pin stores; the pin refuses a store that holds row records (feature packrow) and reads
   one written with row records off.

# Addendum (2026-12-24T14:26Z): text tables, frozen before their held-out fetch
Candidate 0003 = local f54-cand3 779dbf1d8 (on 0001+0002; engine blob c65eeb70, binary sha256 d3822964, built 14:25:15Z).
Development data for text tables: the PDAL CSV and five CSVs from datasets/global-temp, co2-ppm, airport-codes and
s-and-p-500-companies-financials (raw/text/). Held-out, named from listings, fetched after this commit:
datasets/natural-gas ca0c898 data/daily.csv; datasets/oil-prices 3f5f77e data/brent-daily.csv, data/wti-daily.csv;
datasets/finance-vix 13fcb0d data/vix-daily.csv; datasets/population e4add90 data/population.csv;
datasets/exchange-rates 9bb4add data/daily.csv. Hypothesis: delimited numeric tables store fewer bytes than the pin's static
block per record, each record exact; non-table controls (DBF, ULog, LAS, compressed) unchanged. Scored as before.

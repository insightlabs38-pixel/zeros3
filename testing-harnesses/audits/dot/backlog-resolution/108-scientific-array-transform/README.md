# F45: exact scientific value transforms inside native packs

Independent DF135 owner `6a8f18084021014b79f5b379c56c77554baa746e` / engine `09f279f0e8ef237400e423185b922abaf96ff9e2`. F45 found a shuffle/value-transform ceiling on VIIRS; this study measures new actual scientific arrays and **native physical pack** prices, not only a generic external compressor or assumed byte savings.

## Actual independent data

Use the official [xarray example data repository](https://github.com/pydata/xarray-data/tree/a35297e9da2cc99c811014f0c8a4297345a5c28d), pinned commit, and [xarray dataset documentation](https://docs.xarray.dev/en/latest/generated/xarray.tutorial.load_dataset.html). Download files with exact SHA-256 receipts. Decode NCEP reanalysis 16-bit integer air temperatures (2920×25×53), RASM 64-bit float Tair (36×205×275), and NOAA ERSSTv5 32-bit float SST (624×89×180) using scipy netCDF or h5py 3.15.1. Extraction preserves the raw stored array values, normalizing endianness by exact byte swap; it does not apply a numerical scaling or change NaN bit patterns. Each family has first and separate final time panels around 3.9–4.2MB. This test is about decoded array values; no claim is made that the original NetCDF/HDF5 container bytes can be reconstructed from them.

Each 64KiB record has an exact reversible transform: raw (0), byte-plane shuffle (1), row-aware modular left-word subtraction plus shuffle (2), row-aware word XOR plus shuffle (3), or modulo word-width two-dimensional Lorenzo plus shuffle (4). All arithmetic is bit-pattern integer arithmetic including float bit representations. Predictions reset at each independently decodable record and respect row edges. Native pack builder/compressor physically writes each distinct transformed or ordinary record. Repeated transformed identities and raw identities are actually deduplicated in each arm. All arms pay the exact serialized recipe length, including logical ordered record and original-block digests and whole identity. Parse the recipe and recover every original block through native pack reads after actual physical native verification; independently sample 64 actual exact-record 4KiB intervals per representation.

## Results: native static-enabled independent pack path

Development chooses the best transform in each family by total native pack plus recipe bytes. Apply that specific selection to the separate holdout.

| Family | Dev choice | Dev stock → chosen | Holdout stock → chosen | Holdout saving |
|---|---|---:|---:|---:|
| ERSSTv5 float32 | subtract+shuffle | 2,148,896 → 1,878,097 | 2,218,355 → 1,927,114 | 13.13% |
| NCEP int16 | 2D Lorenzo+shuffle | 2,377,034 → 2,161,589 | 2,402,825 → 2,146,451 | 10.67% |
| RASM float64 | shuffle | 1,812,303 → 1,786,811 | 1,847,707 → 1,818,655 | 1.57% |

The same dev-selected transform is best on all three holdouts; combined holdout pack+recipe 6,468,887 → 5,892,220 bytes (-8.91%). The absolute gain is meaningful for two families, but the RASM advantage is weak and subtract/Lorenzo actually lose there. Per-record exact recovery passes every transform on all six datasets, including the nonwinning cases.

64 selected native record reads: ERSST holdout encoded record bytes 2,209,586→1,919,734, with observed range CPU 25.1→31.5 ms; NCEP holdout 2,611,038→2,318,164 and unusually noisy 346→83 ms CPU (do not infer a read CPU win from the contended control); RASM holdout 1,926,836→1,887,315, range CPU 18.3→24.5 ms. These are actual selected full-record reads returning exact intervals; a byte-plane transformation still requires record-level inversion. Native encoding CPU often increases, sometimes substantially. Do not assume universal speedup.

Separate isolated native-compressor cold-style flags (static disabled, native enabled) on the development input only: ERSST raw 2,216,061→1,971,830 (-11.0%), NCEP 2,711,253→2,305,277 (-15.0%), RASM 1,883,230→1,854,471 (-1.53%). These are flags on the same actual pack builder, not full archive staging with dictionaries or a universal cold default.

## Disposition

Held as promising typed decoded-array architecture, not a new native format. Results support selecting by a bounded exact per-block or per-array physical price, rather than universally enabling shuffle or a predictor. Need a verified typed source declaration, native range/closure representation and cross-generation dedup/collection integration. A selective trial should compare actual benefit with encoding/read cost and include raw fallback; no dtype inference from arbitrary bytes. Do not claim full container storage gains unless exact container reconstruction or explicit decoded-array semantics apply.

Reproduce: download the three exact files from the pinned official repository (source.sha256), run extract.py with NumPy/scipy and h5py, then set ZEROS3_ARRAY108_ROOT to fixtures and run TestBacklogArray108 with Go 1.27. Initial unused import build error retained, corrected build and complete six-panel run passed. All dataset, recipe, pack and whole-byte identities and operational measurements are preserved. No native format or cumulative change.

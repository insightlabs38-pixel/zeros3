# DF172 held-out plan, written before any of these bytes were fetched

Engine: the commit that adds this file (frozen). Pin: 11517b73. Development data: TLC yellow 2024-04..06 and rewrites of it by
pyarrow, DuckDB, Polars; ERA5 t2m in HDF5 written by h5py. F52 looked at set A; DF172 has not, apart from its published numbers.

| set | data | measured |
|---|---|---|
| A | huggingface.co koorukuroo/yellow_tripdata: yellow 2025-01, green 2025-01 | every column alone and three more views, four readers; new bytes pin/new |
| B | rewrites of A's yellow by DuckDB and by Polars (column added, dropped, order reversed, row groups reversed, appended, dropped) | new bytes, chunks, CPU; single PUT and 8 MiB parts, 4 at once |
| C | huggingface.co severo/geoparquet (GeoParquet written by others) | exactness of views, `geo` metadata |
| D | huggingface.co Enzoupi/netcdf_croco xios/his.nc (NetCDF4 by an ocean model, 15 MB) | Zarr view: new bytes pin/new, align cost, two readers |

Expected: A: new bytes of the views below 3% of them, at most a fifth of the pin's. B: column order and dropped columns at most
half of the pin's new bytes; nothing worse than +3%; multipart CPU at most 1.10 of the pin's. D: the view below 1% new after align.
All bytes exact, `verify -deep` clean.

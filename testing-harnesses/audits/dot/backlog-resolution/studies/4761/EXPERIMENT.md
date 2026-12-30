# Forced original DuckDB-specific Roaring validity sources

Two original v1.5/v2.0 checkpoint files, 12,419 rows, deliberately heterogeneous null geometry: sparse null and sparse valid, larger sparse arrays each orientation, few/many runs, dense bitmap; original physical validity and semantic rows from DuckDB 2.0.1. Source archives and exact hashes preserved. DuckDB internal Roaring format is distinct from portable Roaring serialization, so the prior generic bitmap codec must not be reused blindly.

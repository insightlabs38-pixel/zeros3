# LR1070: separate actual trace-ID Bloom pruning from physical order
The LR1064 stock writer was automatic; actual Bloom presence can vary
with physical order. Compare arrival/clustered with explicit on/off Bloom,
holding dictionary limit and other writer settings fixed. Inspect real
Parquet metadata, require trace-ID filters really exist where enabled,
and measure actual DuckDB positive and absent-ID reads with exact decoded
oracles. No Iceberg, public backend, or p95 claim.

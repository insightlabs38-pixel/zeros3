# LR1066: cost of stable layout under late trace spans
Follow-up to LR1064's real-clustered-reader result. Price actual new
Parquet bytes when the same count of spans arrive late, either in one
fixed bucket or across all four. Compare immutable base+tail, full
equal-rank recluster and fixed-prefix incremental rewrite. Same pinned
DuckDB, exact row payload truth, no billing or ZeroS3 dedup claim.
The time and bytes of files newly written are measured separately from
the earlier client-file read counts.

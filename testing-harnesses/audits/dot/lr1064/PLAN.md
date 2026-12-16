# LR1064: modern telemetry trace lookup shapes with genuine Parquet I/O
SpurDB docs at 86e194132a2e473a09ed666f7546b9424641d6ae expose random
trace-ID equality, UTC daily partitions and 28/89-result cases. Do not
copy latency or claim full schema or Iceberg fidelity. Use a small
deterministic span-shaped corpus, three physical orderings, two dates,
six-column/full projected and time-only aggregate controls. Price exact
actual DuckDB file reads and 16 KiB unique fetch demand, with independent
logical result comparison. No S3 latency claim. Pinned reader artifact
and actual file reads, not a repeat of the earlier footer-only suites.

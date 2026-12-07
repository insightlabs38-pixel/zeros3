# LR188: Serial CRC slabs first; parallel composition only for large resident buffers

**Limited; no engine worker lanes.** The Castagnoli CRC over ordered concatenation is exactly reproducible with length-aware polynomial shifts. Every result matches the single contiguous standard-library CRC for 640 generated buffers, including empty parts, uneven partitions, 2–4 workers, and a reused helper. Race passed. Pack-body SHA-256 remains separate and unchanged.

225 discovery samples across three processor settings; 144 rotated confirmation samples on two pinned CPUs. Inputs are already resident: no I/O or row geometry parsing. Medians:

| Index bytes | Per 52-byte row | Serial 16 KiB slices | Whole serial | Reused helper |
|---:|---:|---:|---:|---:|
| 53,248 | 9.49 µs | 2.17 µs | 2.06 µs | 3.04 µs |
| 425,984 | 74.27 µs | 16.73 µs | 16.34 µs | 20.17 µs |
| 3,407,872 | 625.0 µs | 147.3 µs | 146.2 µs | 150.6 µs |
| 13,631,488 | 2.468 ms | 0.683 ms | 0.695 ms | 0.412 ms |

Launching workers helps only near the large end and varies with processor availability. Reusing a worker does not eliminate handoff cost; using a second core also competes with native foreground work. Favor serial slabs of bytes already buffered without a second input pass, preserving ordered parser failures and the authoritative complete CRC. Treat parallelism on exceptionally large, already-resident indexes as a future measurement, not a default.

Reproduce with Go 1.27 and code/lr188_crc_test.go (set GOMAXPROCS=2 and use the race exact test). Discovery used code/lr188_discovery.go.txt as the test file, GOMAXPROCS 1/2/4, 50 ms and three repetitions. Confirmation uses 45 ms and six alternating nonparallel/parallel arm orders on two pinned CPUs; the logs list them. [Primary sources](SOURCES.md).

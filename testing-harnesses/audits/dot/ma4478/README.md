# MA4478: RocksDB metadata ranges repeatedly authenticate the entire tail
Five actual RocksDB format-5 SST files (CRC32C, LZ4); 53 signed ranges, ordinary and race, with identical counters and exact bytes. Direct component measurement reused a warm parsed recipe but opened a fresh native source for every range.

| SST table | Data blocks | Bytes fetched for a 53 B footer |
|---|---:|---:|
| Small, flat index/filter | 147 | 5,534 |
| Wide, flat index/filter | 9,363 | 287,111 |
| Wide, two-level index/full filter | 9,363 | 290,019 |
| Larger data blocks, two-level index/full filter | 2,260 | 197,433 |

The metaindex, top-level index, full-filter and properties probes all fetch those same whole-tail bytes per range. The partitioned-filter table was rejected by the native codec and still returned all nine exact signed ranges through fallback. This is component demand through the existing authenticated format, not remote transfer, client latency or storage amplification. The SST recipe's single tail digest prevents a writer-only compatible split of this tail. A narrower separate opportunity is eliminating the redundant member length lookup without changing authentication or fetched bytes.
Producer inputs and SHA-256 are in raw/materialize.log. Reproduction regenerates the geometry using rocksdict 0.3.29 (see wheel receipt); a newly generated table may have its own RocksDB session metadata.

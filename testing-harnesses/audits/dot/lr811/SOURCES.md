# Visibility and storage-pressure readings

- [CakeMask, FAST 2027 accepted abstract](https://www.usenix.org/conference/fast27/presentation/yan)
  moves recent visibility changes out of a compact base representation.
  The prepublished abstract motivates checking what information the
  older-location representation actually consumes. Do not transfer
  its HTAP bitmap or its performance numbers to this record log.
- [Mind the Buffer, PVLDB 2026](https://www.vldb.org/pvldb/vol20/p784-chen.pdf),
  §§4.1–5, separates structural metadata capacity from transferred
  bytes and workload cost. Measure older-slice backing capacity and
  physical record bytes independently, with locality controls.
- [Terark-DS, PVLDB 2026](https://www.vldb.org/pvldb/vol19/p822-zhang.pdf),
  separates data layout and invalid-data collection costs for
  separated logs. This experiment does not change what compaction
  collects, any remote path, or the bytes it rewrites.

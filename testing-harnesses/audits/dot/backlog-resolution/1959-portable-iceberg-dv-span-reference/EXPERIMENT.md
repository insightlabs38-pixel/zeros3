# Span-first portable Iceberg V3 deletion vectors, Puffin and external interoperability

Owner DF215 Ideas: native sorted position deletes per file, materialized as position-delete Parquet for v2 or deletion vectors for v3. Extend 1936 actual changed-row-group proof. Reference only: sorted merged row spans directly produce adaptive portable Roaring array/bitset/run containers, no per-deleted-row materialization on long runs. Explicit high-32 key and low-16 container geometry, correct mixed endianness, CRC and Puffin offset/length/cardinality metadata. Read independent PyRoaring 1.2.0 (official PyPI hash verified) actual producer portable blobs, and independently decode native outputs including multi-DV Puffin. Four actual Arrow-produced position-delete panels, controls sparse, alternating dense, million contiguous, high 32-bit and signed-63 boundary, mixed container types. Compare actual file bytes, not just bitmap sizes; no empty delete emitted in future actual commit. No production API, no mature native table merge-on-read yet.

Primary specifications consulted 2026-12-26:
- Apache Iceberg table spec: https://iceberg.apache.org/spec/ (delete sequence, partition identity, one DV per referenced file, old position deletes covered by new DV; v4 colocates DV in data entry).
- Puffin: https://iceberg.apache.org/puffin-spec/ (framing, checksum, required identity and cardinality, no blob compression).
- Roaring interoperability: https://github.com/RoaringBitmap/RoaringFormatSpec (portable 32/64, exact run/offset header semantics).
- Iceberg Go API: https://go.iceberg.apache.org/api.html (modern v2/v3 merge-on-read, retry and replacement boundaries).
- Mumbling: https://github.com/apache/iceberg/blob/main/format/mumbling-spec.md (v4 inline manifest deletion positions, distinct from row DV Roaring).

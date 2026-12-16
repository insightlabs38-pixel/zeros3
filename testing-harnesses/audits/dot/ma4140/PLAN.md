# MA4140: attribute large allocation on a tiny Zstd SST

MA4110's replay batches on the 6,059-byte real RocksDB Zstd SST allocate
roughly 80.5 MB even after removing duplicate recipe parsing. In complete
short replay, stock retains window slack and match-link storage sized by
the advertised frame window. The full validated plaintext profile may
need much less. Factor history limit, exact-span position ring with
unchanged hash width, and bounded in-memory unit reader independently.
Don't change parse or range restart paths, index hash, source proof,
read charging, or serialized recipes. For opaque/non-model frames and
generic streaming readers keep stock sizing. Include all successful
real SST/Parquet controls and exact duplicate-free output/range receipts.
Do not promote until short and long real Zstd frame paths have separate
controls and same-size plans are reproducible.

[RFC 8878](https://www.rfc-editor.org/rfc/rfc8878.html) and
[RFC 9659](https://www.rfc-editor.org/rfc/rfc9659.html) distinguish the
standard frame window from operational allocation limits. This probe
does not reduce the advertised window or change generic decoding; the
internal replay receives all block sizes from the already validated
skeleton and the same plaintext. The complete-frame bound is not safe
to infer for a restart or an unbounded generic frame reader.

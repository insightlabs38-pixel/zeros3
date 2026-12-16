# MA4140: attribute large allocation on a tiny Zstd SST

MA4110's replay batches on the 6,059-byte real RocksDB Zstd SST allocate
roughly 80.5 MB even after removing duplicate recipe parsing. In complete
short replay, stock retains window slack and match-link storage sized by
the advertised frame window. The full validated plaintext profile may
need much less. Factor history limit, exact-span position ring with
unchanged hash width, and bounded in-memory unit reader independently.
Don't change parse or range restart paths, index hash, source proof,
read charging, or serialized recipes. Keep stock history and ring sizing on non-model frames. Keep stock
unit-buffer sizing for generic streaming readers. Include all successful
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

Independent inspection through the installed Zstd 1.5.7 library located
all three original frame starts at SST offsets 2, 2798 and 4104. Their
decoded sizes and declared windows are 5,243, 3,893 and 2,505 bytes.
All three imply an original 2 MiB match-position ring **if** replay
chooses a modeled block. The dedicated native fixture test verifies
whether each does and records the true actual capacity of each factor.

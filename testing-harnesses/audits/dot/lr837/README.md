# LR837 · Validate fully without paying for every owning representation

[Streaming Validation of JSON Documents Against Schemas (PVLDB
2025)](https://www.vldb.org/pvldb/vol19/p509-mamouras.pdf)
distinguishes exact schema validation from constructing a large
parse tree. [WOFS (OSDI 2025)](https://www.usenix.org/system/files/osdi25-pan.pdf)
uses compact per-operation metadata representations instead of
materializing multiple conventional structures. Neither makes
it sound to relax ZeroS3 hashes or change its existing JSON
interpretation.

For the existing binary format, the validated record already
contains 32 digest bytes and four length bytes. The owning
text reference on amd64 or arm64 typically adds a 24-byte
descriptor and 64 hex bytes per occurrence. The accounting
model spans 64–327,680 rows per manifest and records only that
representation cost. It does not model actual heap, allocator
rounding, checksums, or I/O. MA3034/3035 measure the specific
transfer using the existing exact binary parser, unchanged
JSON fallback and the exercised bundle APIs.

# MA2416: qualify bounded scratch and batching for multipart ETags

Use a 256-byte local buffer to decode canonical binary part tags and write several tags per digest update. MA2413 found both reuse and batching improved the isolated routine; neither changes the S3-compatible wire ETag, stored-tag error, part order, checksum proof or object publication. Check exact stock digests through the maximum number of parts and errors on a batch boundary; re-run genuine signed completion, replacement, checksum and single-PUT-vs-multipart controls. Both Linux builds and targeted races are required. No claim about latency of real multi-gigabyte completions.

## Qualification
- Baseline `1e8387833974f850320e4300b07b1a7cdcfc0d91`; qualified engine SHA-256 `173679e2c04b17ea46e1a4c045b9ea28bef3e1ae52013db7c39d2eac474195cf`.
- Exact stock ETags at ten cardinalities through 10,000 parts, plus identical errors on four malformed/mismatched stored tags immediately after a full digest batch.
- Six focused checks, three targeted race checks, producer identity and Linux amd64/arm64 builds passed. Genuine API-path controls include checksums, replaced parts, full reads and ranges, and distinction from single PUT.
- MA2413's isolated 10,000-part routine went from about 550 to 361 us and from 10,003 to 3 allocations. This qualification does not add a completion-time claim.

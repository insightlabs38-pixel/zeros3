# Multipart completion: detach large immutable part validation
Copy the selected part pointers under the same state lock,
then verify quoted ETags and minimum non-final part sizes
outside it for selected wide requests. Existing pointer
immutability is already relied on for assembly. Preserve
the exact error order: no upload, then per-request
missing/ETag checks in query order (first error wins), then
size checks. No changes to pinning, binary digests,
publication order, or marked read semantics. Keep the old
serial path below 512 requested parts. Price wall and held
lock separately with two stocks, sample early-error costs,
and exercise genuine signed complete/replacement/replay.

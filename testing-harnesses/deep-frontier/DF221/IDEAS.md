# DF221 ideas beyond the mission

- **REAPI over gRPC** (ByteStream, FindMissingBlobs, BatchUpdateBlobs, GetActionResult with inline outputs). Needs HTTP/2 framing and gRPC
  status codes, which the standard library serves only with TLS; the closure rules and the commit here would carry over unchanged.
- **Compressed blobs** (`/cas/` with zstd, REAPI's `compressed-blobs`): clients send what they compressed; stored as they come and
  served to clients on slow links, as DF175 does for DEFLATE.
- **Leases for builds without the bytes**: a client that took a result without its blobs could hold that generation (the `hold` of the
  lookup exists) for the length of its build, so that no trim or `-keep` can take the blobs before it needs them.
- **One cache for the go command and Bazel**: gocache's `xx/ID-a` entries are single-output results; both could be one tree with two indexes.

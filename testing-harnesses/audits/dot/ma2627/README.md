# MA2627: validate source identity after an ordinary atomic replacement

The existing best-effort size and modification-time guard
also misses an atomic replacement with the same timestamp.
Compare file identity in the single and native directory paths
as well as size and time. Use a local writer replacing one file
with a same-length body via rename while a signed transfer is
in progress. The unchanged sibling and prior destination bytes
must remain exact; in-place same-inode timestamp-preserving
rewrites remain outside this check. No filesystem format change.

Scope is the current Unix engine and a Linux native test.
A future native Windows port should capture file identity
through an open handle: Go's Windows path-based FileInfo
can fetch its file ID lazily when SameFile is called.

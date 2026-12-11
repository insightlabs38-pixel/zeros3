# MA1260: a drained lease is not a complete HTTP body

Eight repeated native race runs passed both tests: a bounded independent
cursor restores exact source bytes, and Close does not release an
active source read. This helper waits for the actual ReadAt to finish
before notifying the source owner, even if Close returned earlier.

This is **not** a complete Go HTTP request Body for a potentially
blocked source: the waiting Read does not return until the underlying
ReadAt returns. [Go's request contract](https://pkg.go.dev/net/http#Request)
distinguishes that from the obligation to unblock Read on Close.
Keep this as the ownership control; MA1262 tests a distinct bounded
buffer whose consumer can unblock without releasing the producer's
source. No ZeroS3 code or request behavior changed.

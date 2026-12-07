# MA300: assemble the multipart ETag without per-part allocation

**EFFECTIVE on wide part lists.** Decode each part's validated 32 hex characters into one reused 16-byte scratch array, feed the same binary part MD5 bytes to the same multipart ETag operation, and emit the final hex digest plus the part count from one owned result. Lower and upper case hex acceptance, part order, count encoding and errors do not change. This is an S3 wire identity convention, not a security-proof algorithm.

| Exact multipart ETag operation | Heap per ETag old → new | Candidate / stock A/A |
|---|---:|---:|
| 1 part | 80 → 48 B | .970× / 1.031× |
| 32 parts | 576 → 48 B | .743× / .955× |
| 512 parts | 8.26 KB → 48 B | .552× / 1.017× |
| 10,000 parts | 160.07 KB → 48 B | .675× / .988× |

Over 15,000 generated tag forms include malformed-length, invalid bytes and case variations; results and errors match exactly, including nil/empty historical behavior. Normal and race tests include actual multipart completion, SHA/deep verification, and concurrent completion behavior. Timing isolates ETag assembly with in-memory metadata; it is not whole-object upload, recompression, or completion latency. [Reproduction](REPRODUCE.md).

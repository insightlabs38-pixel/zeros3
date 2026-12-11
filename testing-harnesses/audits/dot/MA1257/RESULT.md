# MA1257: reuse one proof for a single native pack PUT

**Outcome: standalone candidate.** A single physical pack up to 16 MiB
already needs an owned PUT buffer. Read it once and use that exact
buffer for both SHA-256 proof and the signed body. The existing request
loop still owns credentials, deadline, semaphore, retry behavior,
status and counters. Publication still requires HEAD and full signed
readback. Multipart and bundled preparation are unchanged.

Pinned DF69/70 `08fcb4bc81baa544ca6de6cd497847a66afe47a3`. The patch
applies with zero fuzz and reconstructs
`0be7776f72656baad7b42a835b56e4dc304962df951476aec71710e8e8e15bef` with
unchanged producer keys. Five normal/race groups passed. The new
fixture qualifies a 5.25 MB single PUT, a 2.56 MB two-pack bundle and
a 19.94 MB multipart upload, followed by 12 exact signed ranges per test
lane, whole-object recall/reopen and deep Verify. Linux amd64 and
arm64 no-CGO builds also passed.

[MA1252](../MA1252/RESULT.md) separates client allocation and source
passes; this change does not remove the part-sized buffer. No
production timing or physical-disk saving is inferred from the test.
The ReaderAt ownership/transport study remains separate.

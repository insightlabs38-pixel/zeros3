# MA1790: real HTTP chunked transfer, threshold and full-pack rollover

Pinned DF79 with isolated experimental generators from MA1785, MA1786 and MA1788. A loopback HTTP server records real chunked framing (not just an in-process ContentLength field). The stock loose, pooled async direct-pack, and pooled inline direct-pack cases each write 256 KiB minus one, exactly 256 KiB, 256 KiB plus one, and 64 MiB plus a 123 KiB tail. Status and ETags match; after close/reopen each case verifies three exact signed 4 KiB ranges. 12 successful uploads and 36 range checks.

Short stays loose; both threshold and oversized cases select the pack path. The large rollover writes two data packs plus the existing metadata pack, compared with only the metadata pack in stock. These are single per-lane checks for stream framing and correctness, not latency estimates. No code or configuration changes for users.

Reproduce on disposable pinned source: apply the three generators in order, gofmt, add this test to the root, run `go test -short -v -count=1 -run '^TestMA1790RealChunkedPut$'` with ext4 **GOTMPDIR** and loopback HTTP available.

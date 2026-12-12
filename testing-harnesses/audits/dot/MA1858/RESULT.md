# MA1858: Local DEFLATE scratch after raw verification reuse

Actual native deep Verify on the same sealed local fixtures. Both arms
already reuse raw reads. The test arm also lends separate per-worker
stored and decoded slices to the existing DEFLATE decoder, checking the
declared length and digest exactly as before. Both reachability and
whole-object digests still execute, and all 24 reports and 72 signed
after-verify ranges matched.

| Record layout | Allocated before | Allocated with DEFLATE scratch |
|---|---:|---:|
| 4 KiB DEFLATE | 24.64 MB | 6.30 MB |
| 64 KiB DEFLATE | 82.46 MB | 5.29 MB |
| 256 KiB DEFLATE | 60.66 MB | 2.83 MB |
| 64 KiB raw control | 4.84 MB | 4.86 MB |

For 64 KiB DEFLATE, median process CPU fell 204.9→137.7 ms. The 4 KiB
and 256 KiB CPU improvements were smaller. No general speed, RSS,
disk I/O, or other-codec claim. Only private read-and-discard or
hash-and-discard callers could use this lifetime.

Reproduce with the adjacent generator/test/launcher, MA1857 and MA1826
source support, pinned DF79, and the LR596 corpus. The clean candidate
must explicitly restrict both buffers to local verification.

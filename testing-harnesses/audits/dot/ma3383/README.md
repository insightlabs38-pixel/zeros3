# MA3383: independently bound DF104 shared-journal comparison reads

The shared reader needs exact bytes for authenticated units, not
arbitrary trailing journal space. Price the stock size, truncate
each read at the end of the last fully covered unit, then independently
price declining to read through large gaps. Count reads, bytes and
scratch capacity at the real read seam on dense and sparse ext4
fixtures. Preserve every comparison and contradiction. Re-run the
official native real-segment/shared-publish test for all three arms.
No claim about whole-store reopen time.

## Result
Ordinary and race passed every fixture and the real DF104 segment
and shared-open contradiction check in all three arms. The geometry
test deliberately had unused journal bytes after relevant units.
The 256 contiguous synthetic units dropped covered reads from
1,048,576 to 42,880 bytes with one read in both cases. For 256
units spaced 256 KiB apart, tail-only trim kept 64 reads and cut
67.1→50.4 MB; refusing the gaps cut to 42,880 B but required 256
reads. Hold gap cutting: that is a real I/O trade, not a default.
MA3389 measures the same accounting on actual mixed journals.

# LR447: does an oversized scan evict useful persisted remote pages?

Keep the existing cache, materialize no second mirror. LR444 used short
rotating requests; LR446 tested full reads that fit. Here warm the same
signed narrow nginx ranges, reopen to discard in-memory cache, insert
either no request, a single range of curl, or one whole curl stream larger
than the disk cap, then reopen and check the identical nginx reads.
Repeat on 1/2/4 MiB, loopback S3, real measured disk blocks and bytes.
Track first and last nginx phases independently from the inserted read.
No changes to cache priority unless a real peer regression isolates
persistent eviction rather than memory or codec effects. No WAN or
firmware I/O claim.

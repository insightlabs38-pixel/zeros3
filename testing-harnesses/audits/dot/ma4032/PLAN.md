# MA4032: clean, bounded verified-window reuse for signed ZN7

Reuse decoded windows across direct pieces only for a request
wider than one authority piece. Trim retained decoded windows
to 256 KiB after each joined piece; leave the within-piece
decoder budget and parsed dependency state untouched. Keep the
normal allocating output and whole-read path; no MA4030 stacking.
Verify actual signed ranges, separate request cache identities,
tiny single-piece bypass, per-piece trim, and concurrency under
normal/race. Require one producer stamp, both Linux builds and
an exact inverse. The bound is retained decoded bytes, not RSS
or all metadata; the candidate does not establish fleet p95.

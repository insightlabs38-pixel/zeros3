# LR922: keep logical quarantine bytes, measure physical holes separately
Linux [data/hole seek documentation](https://man7.org/linux/man-pages/man2/lseek.2.html)
allows a filesystem to report less precise extents. ZeroS3 already
uses an extent-aware whole-file copy elsewhere; a redo suffix has
a different offset, byte cap, immutable temp and failure contract.

Twelve native ext4 comparisons matched exact range SHA-256 and
length, varying dense/sparse/mixed input, aligned/misaligned cut
and two caps. On the larger misaligned sample (16.78 MB logical),
a sparse extent copy allocated 28,672 B instead of 16.78 MB; the
mixed sample went from 16.78 to 2.13 MB. Dense controls used the
same blocks. No engine patch, latency or power-loss claim.

MA3438 separates bounded memory from physical conservation by
measuring real quarantine allocation. Only consider extent-aware
redo if that path densifies sparse input. Any native follow-up
must retain byte and cap parity, descriptor-position independence,
unsupported-filesystem fallback, and the same durable publication.

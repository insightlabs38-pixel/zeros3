# LR902: Full authentic raw disk images as the low-entropy holdout

Test the exact Gear candidates from LR900/901 on full OpenBSD 8.0
installer disk images from the publisher. Select amd64, i386 and
arm64 up front; keep every architecture regardless of the result.
Publisher SHA-256 digests and sizes are frozen, and the bench
reads them as data without booting or mounting anything.

Report repeated-byte mass, exact cut digests at four streaming
widths, paired bulk/fragmented scan times and each negative control.
No deduplication-space benefit is possible from boundary-identical
skipping alone. A win on one padded architecture is not evidence
that ordinary uploads should pay for the same gate.

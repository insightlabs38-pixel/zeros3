# MA1654: verify cache residency before claiming cold reads

On this cloud host a fresh, synced 4 MiB scratch-file calibration
was fully cached, then dropped from 1,024 resident pages to zero
after file-scoped advice. All seven next reads had 4 MiB in the
process storage-read counter. So the counter and the residency
probe can distinguish this calibration's cold and warm views.

Actual DF77/78 active segments behaved differently. Even after
explicit sync and file-scoped advice, [mincore](https://man7.org/linux/man-pages/man2/mincore.2.html)
reported every page resident before each read (168, 682, and 829
pages by fixture). Device-attributed reads remained zero in all
84 samples. Authenticated units and signed survivor checks matched.

This confirms [MA1651](../MA1651/RESULT.md) did not establish a
cold-segment comparison. Do not describe advice alone as a drop or
generalize warm request wins to device I/O. A useful next control
is a byte-identical test copy under a fresh inode, with residency
measured before issuing any unit reads.

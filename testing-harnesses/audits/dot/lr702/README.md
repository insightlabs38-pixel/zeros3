# LR702: Prove zero tiles from bytes, not allocation hints
Linux's [lseek manual](https://www.kernel.org/pub/linux/docs/man-pages/book/man-pages-6.06.pdf#page=362)
distinguishes allocation holes from sequences of already allocated zero bytes;
filesystems need not expose all holes. ZeroS3 similarity streams may also
come from a packed decoder rather than a filesystem file. Treat hole
metadata as neither a complete position map nor a substitute for observed
bytes. The relevant comparison in MA2257 includes both ordinary full streams
and file-backed sparse controls; the proof only concerns a bitwise comparison
of the bytes already obtained in the read buffer.

In a bottom-k distinct set, replacing a consecutive run of identical
eligible hashes by one insertion is exact. This does not apply blindly to
the separate region features, whose sampled positions and adaptive level
matter. The shortcut includes the 15-byte lookahead; boundary windows are
not elided unless their complete data is provably zero.

The [RubikFS FAST '26 study](https://www.usenix.org/system/files/fast26-huang.pdf)
groups similar bytes to improve read-only compressed images, a separate
application already measured in LR667/LR670. MA2257 neither changes grouping
nor reimplements its layout. Next gate MA2262 uses a genuine SQLite schema
with loaded versus sparse BLOBs, exact native indexes and A/A source-read
controls across versions. No format or similarity ranking change selected.

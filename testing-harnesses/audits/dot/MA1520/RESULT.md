# MA1520: native entropy rescue census on real artifacts

Scan 3,476 full 64 KiB windows at two alignments across the published Git/FFmpeg archives, the Go compiler and linker, and one ZeroS3 test executable. Alignments overlap, so this isn't a count of independent blocks. Of 978 windows that the entropy gate skipped, the fixed 512-byte anchor found no candidates. Force the real encoder on every eleventh skipped window as a check: 86 exact outputs, none smaller than the normal chosen format.

This does not prove no other natural long repeats exist. It independently supports holding the [MA1518](../MA1518/RESULT.md) rescue logic despite the positive synthetic controls. All verified format proofs remain in place; no output was published from this census. The receipt includes each input hash. To reproduce, use the MA1518 engine test diff, the MA1510 archives, the toolchain binaries, and an independently built source-stamped ZeroS3 test executable. No actual binary is redistributed here.

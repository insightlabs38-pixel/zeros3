# LR865 — scoped local file copy, not a reflink claim

[Kelvin, FAST 2027 prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-dai.pdf)
illustrates why avoiding intermediate userspace copies can matter, using
specialized kernel machinery not assumed here. This isolation instead
compares Go's bounded CopyN when it sees a plain local file descriptor
versus an ordinary wrapper. Every transfer also calls Sync, verifies
the copied SHA-256, and excludes the sentinel after the limit.
[Linux copy_file_range documentation](https://man7.org/linux/man-pages/man2/copy_file_range.2.html)
distinguishes a copy from optional filesystem reflinking.

All 42 exact copies and four short-EOF cases pass. On 12 MiB files, the
plain descriptor uses 0.560× paired CPU (seven of seven lower) versus
0.925× for identical stock. Per-copy Go allocation is 24 B instead of
32,800 B at both sizes. Wall differences and 64 KiB CPU are noisier.
All ext4 destination block counts are identical. The reflink probe
was unsupported, and no syscall trace was taken. Only the copy phase is
measured, not an actual pack repair. Keep the default until a scoped
local repair A/B preserves the staged-file proof and verifies whole-run
benefit; never bypass the overlay for a remote stub.

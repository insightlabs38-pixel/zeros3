# LR1122: source reflink could avoid a second base hash, where supported

[Linux FICLONE](https://www.man7.org/linux/man-pages/man2/FICLONERANGE.2const.html)
documents atomic cloning of one file and copy-on-write isolation of
its shared extents on a supported same-mount filesystem. An
alternative to DF119's dual-verified hard-link to an old backup is
to clone the stopped source file directly, then hash the *resulting*
independent inode once against the newly generated inventory. This
would not inherit proof about another file or relax the remote whole
proof, source capture boundary, output file fsync, or directory
publication order. It would still share media failure risk.

Native mount probe uses only disposable files and forces reflink so
ordinary copying cannot masquerade as a success. No production path
changed. A supported-device test should measure actual unique extents
after prune and copy-on-write mutation (not sum per-file allocated
blocks), protect sparse semantics, and force both clone refusal and
interruption. There is no deployment or performance claim.

# LR865 — direct local file staging, without claiming storage cloning

[Kelvin, FAST 2027 prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-dai.pdf)
uses a specialized kernel module to avoid user-space intermediate copies.
ZeroS3 cannot assume that mechanism. The standard Go toolchain already
tries native file-to-file transfer when it can see a local file descriptor
inside a limited reader. The existing generic pack wrapper intentionally
works for remote stubs, where that local descriptor is not the pack body.

Test only the bounded transfer on owned temporary files on the cloud ext4
volume. Same source, destination filesystem, byte bound and Sync in every
arm; compare stock wrapper, bare local descriptor, and same-code placebo.
Check trailing sentinel exclusion, short-input errors, exact full SHA-256,
assigned bytes, allocated blocks, user CPU, wall and Go allocation.
No change to real repair or verification yet. Kernel-assisted copying is
not physical block sharing: the separate reflink capability probe returned
unsupported. Strong evidence still needs an actual repair holdout before
any source adoption.

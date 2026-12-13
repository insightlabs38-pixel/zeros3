# Packed-tail audit: don't infer atomicity from one write

The reserved-footer candidate changes the backing capacity of the in-memory
index slice. Its existing footer encoding, positional tail write, file sync,
staged readback validation, link-or-rename fallback, parent-directory sync,
and locator publication are left in place. A large positional write is not
assumed atomic. The existing process cut tests are evidence about named
publication boundaries, not every possible power-loss storage state.

[WOFS (OSDI 2025)](https://www.usenix.org/system/files/osdi25-pan.pdf)
groups checksummed metadata while keeping an explicit ordering point in its
persistent-memory setting. The useful analogy is preserving the publication
boundary, not copying its kernel or persistence model.
[Jeon et al. (FAST 2025)](https://www.usenix.org/system/files/fast25-jeon.pdf)
only bypass journal writes under specific device atomic-write limits, and keep
the ordinary path when those limits do not apply. No comparable guarantee is
established for this audit machine or for ZeroS3's multi-megabyte tail.

MA2811's slab experiment saved more temporary allocation but splits the tail
write. Before considering it, test ordinary interrupted seal recovery with
a representative large tail and old-reader/session controls, distinguishing
process exit from power loss. Measure write count and complete seal time on
more than one storage class rather than transferring the papers' numbers.

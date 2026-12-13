# Namespace barrier design readings

- [Oxbow, OSDI 2026](https://www.usenix.org/system/files/osdi26-kim-jongyul.pdf),
  split journaling stages foreground fsync inputs separately from
  device-side work. ZeroS3 has no computational SSD in this test.
  The useful question is whether staging and namespace publication
  can be measured separately, without changing acknowledgment.
- [WOLVES, OSDI 2025](https://www.usenix.org/system/files/osdi25-pan.pdf)
  reduces ordered metadata I/O using checked packages on PM. This
  test does not assume PM semantics; it asks whether larger ordering
  groups remove real directory barriers on ordinary ext4.
- [Pillai et al., OSDI 2014](https://files.usenix.org/s3fs-public/cdn/osdi14-paper-pillai.pdf)
  distinguish operation atomicity from persistence ordering across
  filesystems. A successful rename, or a process reopen, is not a
  proof of arbitrary crash durability. The hosted finite model is
  conditional on explicit successful directory and data barriers.

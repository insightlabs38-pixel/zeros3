# Beyond DF202
- **A journal that is sealed only where that frees something.** Without hole punching a seal adds its segments to a journal that stays. Rotating the journal file would free the space on every
  system, but changes what an older build can open.
- **Mounts outside Linux.** FreeBSD has the FUSE protocol with its own mount call and small differences; on macOS an NFS server on loopback would do without a kernel extension.
- **Attributes of Macs and FreeBSD in trees.** FreeBSD's user namespace maps to `user.*` directly; macOS needs a rule for names such as com.apple.FinderInfo that survives the way through Linux.

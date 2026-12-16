# MA4348: measure retained metadata for large directory enumeration
Go WalkDir retains the sorted os.ReadDir result while descending.
Estimate whether narrow name+type entries really save live heap
before adding a custom walk. Use the same Go implementation's
batched File.ReadDir with exact name/type/order and FIFO/symlink
controls, compare several batch widths, collect total allocated
and post-GC retained bytes, and time the warm local directory
phase alone. No production walk behavior, dependencies or on-disk
representation change.

[Go WalkDir source](https://go.dev/src/path/filepath/path.go) documents
whole-directory buffering for deterministic sort. The [NFSv4.2
September 2026 draft](https://datatracker.ietf.org/doc/html/draft-ietf-nfsv4-uncacheable-directories-12)
makes clear that directory entries and subsequently read attributes
have separate lifetimes. Here only Name/Type are reused from this
walk's observed entries; size or content will still require the
current file-open/stat path. The ext4 experiment is not an NFS result.

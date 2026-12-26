# Beyond DF209
- **Digests of parts.** A compare without a base fetches chunks that are partly overwritten. If the receipt kept the digests of the parts that a checkout wrote (32 bytes each), a pruned base would cost no more than a present one.
- **Reflinks.** On Btrfs and XFS a clone of the disk could take the edits and replace it by a rename: no second write, and an old disk for those who have it open.
- **Check-in.** The other direction: a disk that a guest changed becomes the next generation from what qemu's own dirty bitmap names, without reading the rest (with D176-1).
- **Online import of streams**, as a stage (DF206) of the volume, so that a cut one leaves no head.

# DF99 ideas (future work only)

- **Shared durability across a batched import.** A steady-state authority import costs about 5 fsyncs
  (CAS staging and flush 2, authority record group 1, segment 1, visibility journal 1; raw/fsync-*).
  A batch publishes item by item, so it pays them per item. Sharing them would need every item staged
  (CAS + records) under one flush before any item becomes visible, then one multi-item publication unit.
  That is a storage-level change to importAuthorityClosure/publish. On this host an fsync costs about
  0.2 ms (about 1 ms per item against 2.6 ms of verification CPU), so it was not measurable here; on a
  device with millisecond fsyncs it would become the batch floor.
- **Feed the partition's source descriptors into the native windows.** The partition's batched source
  describe and each window's own describe read the same descriptors twice. That is about 1.5 KB per
  ordinary object (rerun +0.5 MB per 300 objects; raw/e2e-*). Handing them over would remove it, but
  the window would then commit against an older source observation.

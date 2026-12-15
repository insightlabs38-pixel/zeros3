# MA3704: distinguish replayed page checks from cold device reads

MA3688 saw 509–510 page reads instead of 256 under tiny
namespace caches, but both arms could reuse the host page
cache. Verify the same 65,536-row native fixture with Linux
DONTNEED on the pinned checkpoint descriptor between arms,
then record /proc/self/io read_bytes and logical checked page
reads separately. Include warm controls and 0 versus 16 MiB
namespace cache. An accepted hint is not evidence of
eviction: require measured positive storage reads before
calling the case cold. Compare exact plans and preserve the
fixture and its original verified seed digest.

Sync the just-copied checkpoint before the eviction hints.
[Linux posix_fadvise(2)](https://man7.org/linux/man-pages/man2/posix_fadvise.2.html)
notes dirty pages might otherwise remain resident. The
[kernel proc documentation](https://docs.kernel.org/filesystems/proc.html)
describes read_bytes as storage-layer accounting, not an
assertion about SSD firmware, upstream host caches, or remote I/O.

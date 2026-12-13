# MA2640: qualify an optional prepared fallback body

Keep the current CLI default. An internal audit opt-in
spools the request using constant Go heap and supplies
the same digest, Content-Length, and seekable retry body
to the existing signed ordinary PUT. Use a real native
endpoint with discovery intentionally unavailable.
Exercise a CMake archive, an empty object, changed source
after capture, interrupted PUT cleanup and missing temp
volume. MA2638 quantifies the disk/time-for-heap trade.

The disk cost and extra latency preclude a silent universal
default. This experiment does not assume all S3 providers
accept streaming unsigned payloads and does not change the
signed upload format.

A same-filesystem copy-on-write staging probe returned
`Operation not supported` on this machine's audit volume.
[Linux documents FICLONE](https://www.kernel.org/pub/linux/docs/man-pages/book/man-pages-6.13.pdf#page=1146)
as a capability of the filesystem, not a portable invariant.
Where supported it may remove most initial scratch copying,
but a production design still needs an aggregate disk cap,
cleanup policy and explicit on-disk failure behavior.

Focused and race checks passed all five signed cases. The
stock and staged paths sent the same 12,988,399-byte CMake
archive digest and metadata; the spool path also handled
an empty object. A rejected PUT left no spool residue. A
missing staging directory issued no PUT. Rewriting the
source after capture did not change the committed body.
Apply only after MA2627 and keep the opt-in experimental.

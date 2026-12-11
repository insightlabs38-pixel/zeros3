# LR529: distinguish reusable metadata from the bytes completion actually needs

[SkySync, FAST 2026](https://www.usenix.org/system/files/fast26-zhang-zhihao.pdf)
reuses storage checksums and hashes when constructing file-sync
deltas, rather than starting metadata discovery from scratch.
The transferable idea is to preserve and reuse an existing proof
for an identical byte interval. The paper is not a multipart
proof or an argument for combining unrelated part hashes.

[Amazon S3's multipart checksum documentation](https://docs.aws.amazon.com/AmazonS3/latest/userguide/checking-object-integrity-upload.html)
distinguishes the conventional multipart ETag from full-object and
composite checksums. It also distinguishes CRC checksum combination
from SHA digests. ZeroS3's ETag can reuse its fixed-size decode
buffer, but unrelated per-part SHA-256 digests aren't a replacement
for its actual whole-object SHA-256 or its CDC stream boundaries.

MA1600/1602 test ETag workspace and reference capacity without
changing proof adoption. In the ordinary fallback, the live
26.84 MB object still used roughly 28.5 MB of allocation, with
425 source reads. A better target is to carry reusable, private
scratch through the same verified reads and release it after one
completion, rather than attempt to remove those reads. Keep packed
and loose sources separate in measurement: their scratch ownership
and byte costs are different.

# MA3194 · Exact frame identity under a recovered same-ID descriptor

Stress the guarded MA3192 patch beyond the main qualification:
identical metadata pages under different snapshot IDs must not share
session arrays; likewise a valid recovered descriptor on the same
inode and with the same length/mtime must not reuse the former
arrays on a new open. The digest, not file attributes or a prior
session, must choose the new token's content. Use a legitimate
local controlled recovery arrangement and signed exact readback.
Do not evaluate existing-token invalidation for out-of-band writes
on this unsupported artificial file-repair path.

# MA1525–MA1526: bounded multipart buffer ownership

**Qualified standalone on DF71/72** (`7f46a23d99a45afe261c205eeb7067023cfeaf32`,
engine blob `6eacd949501922ae8a80a1a84cfdabaf6434440a`). Apply
`offload-multipart-owned-buffers-df7172.patch` with zero fuzz. No
change to chunk size, fanout, signing, payload bytes, or retry policy.

Each multipart upload used to allocate a fresh full buffer for every
part. The four in-flight slots now own reusable slices. A goroutine
returns its slot only after the part request and its retries finish.
The upload drops all references before completion or abort; no pool
keeps memory alive between uploads. The one-PUT path is untouched.

Paired test MA1525 used the actual uploader with a loopback endpoint
that consumed each payload and checked its SHA-256 against the expected
part digest and signed header, then checked part/ETag order in the
completion request. All 12 runs matched; the larger lane exercised
one intentional 429 retry per run. Its 64,801,772-byte 13-part upload
used a median 66.14 MB → 22.30 MB **allocated across the test process**
(-66%). Four-part control stayed near 19.5 MB. Wall time mixed;
there is no live-heap, peak RSS, or throughput claim.

Native qualification MA1526 retained the same proof and actual
ZeroS3-origin standalone PUT, bundle, and multipart offload plus exact
whole reads and 60 signed range checks after reopen in each of normal
and race. Five focused tests passed in each including producer
identity and raw/blocked remote spans; Linux amd64/arm64 builds passed.
Producer digests remained identical. A combined patch with MA1524
is being checked independently rather than stacking source stamps.

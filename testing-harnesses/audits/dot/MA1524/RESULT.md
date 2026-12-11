# MA1524: verify the single-pack digest during offload

**Qualified standalone patch on DF71/72** (`7f46a23d99a45afe261c205eeb7067023cfeaf32`, engine blob `6eacd949501922ae8a80a1a84cfdabaf6434440a`).
Use `offload-single-upload-df7172.patch` with zero fuzz. No format,
pack naming, bundle, S3 verification, or codec change.

A standalone pack is already named by the SHA-256 of its body. Hash
the actual bytes consumed by upload rather than pre-reading a second
identical stream. Check the body against that ID and the bytes of the
footer against their independent local copy before the final source
read succeeds. Keep full HEAD/GET verification, the original local
layout/index/record validation, and the verified stub path. Recheck
the local footer immediately before building its read index. Bundles
still need a precomputed whole-object SHA for their keys.

[MA1523](../MA1523/RESULT.md) measured 25% fewer total local file-interface
bytes in two raw pack fixtures across the modeled upload plus index
construction. The implementation additionally reads two 64-byte
footer copies. This is not a physical disk, network, wall-time, or
production-workload claim; remote readback remains full-size.

Native qualification (Go 1.27): normal and race each passed all four
focused tests. New end-to-end lane checked 60 signed ranges per mode
after close/reopen, plus exact whole objects, across standalone PUT
(6 packs), bundle (8) and standalone multipart (4). Both Linux
amd64/arm64 builds passed, with a regenerated source stamp and
unchanged producer digests. No real WAN provider was used.

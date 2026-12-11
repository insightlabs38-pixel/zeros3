# MA1579: direct sidecar output, standalone DF71/72 patch

Base commit `7f46a23d99a45afe261c205eeb7067023cfeaf32`;
base engine blob `6eacd949501922ae8a80a1a84cfdabaf6434440a`.
[Apply this patch](append-read-index-df7172.patch) to that base.
Read each blocked table and referenced dictionary directly into its
sidecar buffer instead of allocating an intermediate slice and copying.
No format, table validation, block digest, upload proof, or readback
changes. No changes to remote read/admission policy.

[MA1577](../MA1577/RESULT.md) measured 480 exact sidecars at two
frame widths and two object alignments, with 15–16% lower allocated
bytes and exact read counts and returned bytes for the selected arm.
The duplicate header-read shortcut was not selected; CPU benefit
beyond direct output did not hold. No offload wall-time claim.

Qualification: focused verification and signed single PUT, bundle,
multipart and repeated multipart reads (72 exact responses in each
normal/race lane), producer seal with unchanged producer checksums,
zero-fuzz application, and Linux amd64/arm64 builds.
The source-producer seal describes this standalone source. When
combining with MA1564 or MA1497, transplant logic, regenerate one
combined seal, and rerun final focused checks.

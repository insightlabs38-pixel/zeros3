# MA1527: combined cold-offload upload patch, DF71/72

**Use this bundle instead of stacking MA1524 and MA1526.** Apply
`offload-digest-and-multipart-df7172.patch` with zero fuzz to
`7f46a23d99a45afe261c205eeb7067023cfeaf32`, engine blob
`6eacd949501922ae8a80a1a84cfdabaf6434440a`. One regenerated
whole-source producer seal; producer digests unchanged.

- [MA1524](../MA1524/RESULT.md): compute a standalone pack's object
  digest while uploading the exact bytes; preserve full remote
  readback and all local index/stub checks. No change to bundle keys.
- [MA1526](../MA1526/RESULT.md): reuse four per-upload multipart
  buffers after the corresponding request finishes, including retries.
  No buffers retained across uploads or during finalization.

Go 1.27, normal and race runs both pass actual ZeroS3-origin whole
reads after reopen and 72 signed ranges per mode. Four real offload
lanes: single PUT, bundle, standalone multipart, and a standalone
multipart pack larger than four 5 MiB parts, so buffer reuse is
actually exercised. The separate 13-part fixture hashes every part
and controls one retry; normal and race both matched complete
uploaded bytes and ETags. Four focused race tests and normal
producer identity passed. Both Linux architectures built.

Byte and allocation effects were measured in the component studies,
not a production WAN forecast. The combined qualification changes
neither size thresholds nor remote fanout. See [LR517](../LR517/RESULT.md)
for the threshold tradeoff that remains held.

# Qualification

- Original and combined native fixtures each restored 15 packs, matching
  every file SHA before offload. Exactly 1,830,512 local bytes, 65 GETs
  and 1,826,972 GET bytes. Dry run did not remove or unregister stubs.
- On a deliberately damaged loopback body, recall refused, original
  stub and sidecar bytes were unchanged, and a fresh clean recall
  reproduced the original sealed file. The candidate kept the copy,
  fsync, close, verify, rename, and directory sync order.
- Original, selected and combined restored the native 2,160,131-byte
  LZRC pack with two dictionary records and verified its exact bytes.
- Selected native controls passed ordinary remote recall/readback,
  staged output or refusal, and authenticated restartable ranges.
  Workspace parity exercised different local pack sizes, exact
  corruption reporting, returning callbacks and capacity retention.
- No claims about general production RSS, remote WAN throughput,
  every possible underlying disk, or the full repository suite.
- The selected patch passed five focused race tests, package vet and
  standalone compilation. Reapplied patch matched source SHA exactly.

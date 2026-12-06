# Qualification

- Equal output, calls and bytes for the memory-ablation family on native
  sealed raw, blocked, mixed, long, short and cited-LZRC-dictionary fixture
  packs across three alignment anchors. Verified malformed-length and
  wrong-ID refusals were kept; bytes never publish on failed proof.
- The extra header-read control eliminates exactly one 36-byte local
  ReadAt per eligible blocked record when no dictionary can be cited;
  preserves the call count when a native dictionary is present. In a
  pack with multiple independent failures, removal of an otherwise unused
  read may change which diagnostic would occur first; all are refusals.
- Selected library source passed eight native cases: constructor controls,
  actual loopback readback, offload/recall/collect, and raw, DEFLATE,
  LZRC, parse and disk-cache checks. Same 155 verified entries and
  4,557,616 bytes of loopback range reads as the original fixture.
- Header buffer reuse is an independent, native-checked nonselected source. It reduced
  allocs from 179 to 30 on the cited LZRC dictionary pack atop the selected
  switches in an isolated probe, with exact output and reads. Retained
  without claiming wall gain or adding another switch to the selected code.
- The selected source passed five focused race tests, package vet and the
  trimmed single-file standalone build. Patch application reproduced the
  selected SHA. No whole-repository or WAN benchmark claimed.

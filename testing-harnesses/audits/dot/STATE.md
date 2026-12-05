# ZeroS3 Dot research state

- Status: LR27 complete; claim released. Continue sequentially into MA38.
- Baseline: closed DF38 7a97e801e273c9a56317590a25b14cfd5549bb70. Upstream read-only tip during LR27: DF39 active f0ac703c5f29a8e0f8caa2f60c9010a1981bf1a4.
- LR27: binary manifests + binary J2 cut retained block bytes 16–26% vs ordinary segments. Packing itself allocates 72–75% less than loose files at ingest. Default mixed-pack selection leaves dead bytes; separate aggressive control buys another 18–40% at real rewrite cost. Dictionary and grouping exact experiments retained; no new format.
- Next: LR27 adds a real storage motivation to revisit the existing MA8 direct binary served decoder. Rebase rather than reimplement, compare authenticated native cold and warm read paths with LR27 small objects, plus independently test JSON waste/temporary allocation and binary writer costs. Return to systematic coverage after this evidence-driven detour.

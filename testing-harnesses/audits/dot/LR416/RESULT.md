# LR416: sparse SST seek geometry preserves the dense prefix receipts

Verify both sides of every physical block edge against exact dense byte/entry offsets. All 1,620 native packed range reads matched bytes and fetch statistics. Wide vectors shrink from 131,088 B dense to 4,096 B visible marks at stride 32, or 2,048 B at stride 64 (allocated capacity can retain one extra 16-byte row).

Against a reusable typed plan without cached prefixes, sparse strides used ~95% of range allocations on both wide corpora, equal to dense. CPU directions were mixed/small, with stride 32 on the wide raw corpus 0.94–0.95× and Snappy less consistent. Hold the dense variant. Sparse is an optional, cheap follow-up after the proven typed memo, not a broad throughput claim.

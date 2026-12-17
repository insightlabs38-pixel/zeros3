# MA4646: test the native repair-pack alignment cliff on ext4

Build canonical native raw manifest packs for uniform tiny and mixed
tiny/wider records. Measure real allocated file blocks for group
widths 8, 10, 11, 16, 21, 32, 64 and 1,024. Compare fixed 4 and
16 KiB logical byte ceilings where individual record size permits.
Read the native persisted index and compare every packed payload and
SHA exactly. No live packing, soft budget, or prune policy change.

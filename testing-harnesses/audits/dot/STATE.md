# ZeroS3 Dot research state

- MA53 closed EFFECTIVE, 2026-12-05T09:39:18Z. Grouped native CopyObject with 1,024 unrelated records fell 602328 to 97238 B/op, 1.95 to 1.40 ms. Verified 260,000-posting file open fell 606769 to 336324 B/op, 5.00 to 3.62 ms; bytes and CRC/SHA unchanged.
- Reviewed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 lines 86886–87370. Latest upstream observed at close 34ce7f26bfbdda3a7a17df8126f6cded0d6127c8. Patch-only publication, no disk or wire format changed.
- Next MA54: similarity catalog, stage run assembly, and incremental refresh. See MA53/NEXT.md. No lease claimed.

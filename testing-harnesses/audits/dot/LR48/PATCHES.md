# LR48 patch manifest

Base 71441eebdf2d614abc7c912fd19a150460d65c1b, file zeros3.go. No dependencies beyond base; no new wire commands, reader migration or configuration. See REPRO.md and exact receipts.

brotli-short-block.patch: candidate for integration; hcBrotliz3Derive, preserves first recipe; still validates every admitted result byte for byte.

lz4-minimum-price.patch: experiment retained, not recommended as default; hcLz4z3Analyze, same recipe grammar, different price selection. Independent and can be applied with or without the Brotli patch.

39a5280836f0616ce341442b54efd619fba41b7a8459d0d7313c75bf574ff8d2  patches/brotli-short-block.patch
b48252859785cb814acf2d8ff134583011d9986d516e729964af3fe66fbcecab  patches/lz4-minimum-price.patch

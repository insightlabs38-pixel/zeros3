# Patch manifest

Pinned source is closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b. All targets are lines 114778–116244 in zeros3.go on this pin. No archive format change, migration, third-party dependency or changed encoder recipe.

- selected.patch is the combined candidate for integration. It includes the two optional isolated patches; do not apply them again after selected.patch.
- short-huffman.patch isolates the direct canonical root path guarded by the maximum code length. Long-code sorted decode stays intact.
- cold-dictionary.patch isolates exact dictionary allocation and reader cleanup; the SHA and byte-length gate are retained.

ee7ee0c7be576ca2ba2e1e436b429bca613afa97f5d22511068276beec5d9f4e  patches/cold-dictionary.patch
8b0bd85e873fb7b80a56279d620d56b5ab479c5e635cc197546e63b141ed6364  patches/selected.patch
947990df7f3884badbdc3e324aac9da40d0dab55b623826353ec77bd90dca542  patches/short-huffman.patch

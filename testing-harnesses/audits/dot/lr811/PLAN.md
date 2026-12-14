# LR811 — Actual ext4 allocation holdout for the exact locator suffix lab

LR810 used the Go runtime temporary filesystem, which was tmpfs
despite the ext4 audit workspace. Keep its exact reconstruction and
warmed point-decoder comparison, but do not call its allocated block
counts an ext4 disk test. Rerun on explicitly verified ext4 paths for
both pack corpus and synced suffix models. Price allocated packs plus
locator bytes and map warm point reads using otherwise identical native
geometry. No live disk format change.

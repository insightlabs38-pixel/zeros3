# Reproduce LR104

Use Go 1.27 and a scratch detached DF44 module with selected source
through MA166 (4153db675288bf65623cd1e8b4cfb459598377afa8ea55c52f2c6ea1ec095a3e).
Install code/wrapper_test.go and put_test.go. Use one family of test
files at a time because each repeats the fixture helpers:
- pages_test.go: TestLR104PartPageStorage, incremental mode activation.
- held_pages_test.go: TestLR104FromFirstWrite, pages from first seed.
- model_pages_test.go plus model_test.go: TestLR104RecipeModelAndSingleUse.
Run at GOMAXPROCS=2, GOGC=73 and pin a CPU pair. Each body is written by
native UploadPart; repeated transactions reuse previously verified refs
via native commitPart. Corpus is seeded independently for each mode.
Output reports elapsed commits, raw logical/allocated deltas, page logical/
allocated/file-count deltas, final allocated raw/pages/sealed bytes,
sealed journal offset and three warm SharedOpen times. Physical bytes
use allocated file blocks, not allocated directories/body chunks.

Race-check the exact model and supported v1/J2 modes as in the native
receipt. No main source changes; this is a reproducible research harness.

# Beyond DF210

- **Patches as staged changes of many paths**: a manifest of patches, one per file, decided by one transaction. It needs DF208's metadata changes for what is no content.
- **Merging**: a patch lists the ranges it leaves alone, so two patches of one base that touch different ranges could be applied one after the other without the second one's base existing.
- **A digest that holes cost nothing in** (SHA-256 over the blocks' SHA-256, as S3's composite checksums) would let terabytes of sparse volumes be proven by what they hold. Foreign tools do not compute it.

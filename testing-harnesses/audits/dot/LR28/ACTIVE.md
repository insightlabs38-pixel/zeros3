# LR28 closed

Exact Zstd reader reuse, four-byte match filtering and typed FSE inverse sorting qualified as a no-format-change core candidate. Frame-local model reuse is optional research only: it lowers allocation across equal windows but retains about 16 MiB extra live heap through a raw tail. See README, REPRODUCE and NEXT_UNIT for evidence and the continuation point.

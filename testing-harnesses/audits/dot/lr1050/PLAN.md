# LR1050: SQLite database freelist roles, not another WAL encode
[SQLite's format](https://www.sqlite.org/fileformat2.html#the_freelist)
distinguishes trunk topology from available leaf pages, and
[secure_delete](https://www.sqlite.org/pragma.html#pragma_secure_delete)
changes residual bytes. Preserve all of those bytes, never zero a
page or infer validity from a role bit. [ALEX](https://www.mdpi.com/2076-3417/16/2/672)
and the [2026 B-tree evaluation](https://link.springer.com/article/10.1007/s00778-025-00950-8)
study live-write coalescing and page layout respectively, not an
immutable archive. Existing LR986–LR994 study WALs instead.

Generate matching original and restored scratch databases over
deletion, reuse and VACUUM. Compare fixed 32 KiB blocks, independent
pages and local freelist-leaf isolation (individual/group). Charge
directory records, check all digests and SQLite integrity, and
compare aggregate retained encoded bytes and exact modeled live
read input. No ext4, signed ZeroS3 or deployment conclusion.

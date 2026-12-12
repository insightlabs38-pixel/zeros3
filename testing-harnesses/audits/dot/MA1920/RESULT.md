# MA1920: Small catalog proof buffers and large exact batch checks

Factorial native valid-file verifier, pinned DF79: original 64 KiB
read buffer, bound it to file size (4 KiB floor), earlier MA55-style
batched ordinal checks, both. Four rotated repeats; exact digest,
generation, every ordinal and signed-size check still required.

| Catalog rows | Selected observed resource effect |
|---|---|
| 4 | bounded buffer: ~66.2→4.78 kB allocated per proof |
| 64 | bounded buffer: ~66.2→4.78 kB allocated per proof |
| 2,048 | buffer unchanged; processing timing mixed |
| 131,072 | batch-only CPU 4.96→4.15 ms |

Use the smaller buffer for small catalogs and qualify batching only
on larger ones; do not assume the large-table proportion at every
size. This is the verification function, not a whole stage result.

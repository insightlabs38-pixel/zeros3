# MA229: Reuse raw scratch for every verified snapshot-page read

**EFFECTIVE for allocation.** Leave MA228's stock cache admission
intact. Cache hits already borrowed one request-owned byte buffer,
but cold and rejected pages used repeated read-all growth and discarded
their raw allocations. The walker parses each parent before descending,
and decoded rows own their fields. Use the same bounded scratch for
all reads in this caller only. Read, checksum, parse and error
decisions, persisted formats, and cache budgets are unchanged.

Prove ownership by overwriting every raw byte immediately after
decoding 248 native pages, including distinct and shared dictionaries,
branch rows, long prefix keys, UUID and opaque identities. Every
decoded field remained identical to the independent owner. Synthetic
catalogs and the ordinary corrupted-page diagnostic agreed across arms.

220 observed native catalogs, five arms, including stock A/A and a
separate pathname-allocation arm. Cumulative allocation:
| History | Stock heap | Scratch-only heap |
|---|---:|---:|
| Stable synthetic | 37.29 MB | 30.86 MB |
| Mixed held-out | 184.04 MB | 146.74 MB |
| Shifted held-out | 177.37 MB | 141.68 MB |
| Actual DF44/45/46 Git tree overlap | 12.13 MB | 9.89 MB |

Git comparisons use real paths/unchanged-blob relationships with
surrogate sizes and ordinary GC. Paired wall was .862× vs 1.044×
A/A; the actual heap saving (18.5%) is the stronger result. The
synthetic held-outs save about 20%. Stack hex path alone saves
0.06 MB on the Git workload and is not selected. No disk byte
saving or change to admitted history is claimed.

Selected SHA-256:
`174668e88d9638b893886ef5ab714ee67d204c279d5d0c57a273498ea493cadf`.
See [REPRODUCE.md](REPRODUCE.md).

Focused qualification: ten native and eight race tests passed;
optional physical scale skipped in the native panel. Standalone
Go build, file vet and zero-fuzz patch reapplication passed.

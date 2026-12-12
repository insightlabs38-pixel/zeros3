# MA1983 — retain verifier I/O buffer (initial prototype)

Three valid ext4 image inventories checked six times in paired
rotations. Every accepted path and SHA-256 callback matched.
A single fixed 32 KiB buffer preserves the production LimitedReader
and EOF behavior, not the extent-based MA1981 experiment.

| Valid files | Stock cumulative allocations | Fixed scratch |
| --- | ---: | ---: |
| 384 small | 1,401,864 B | 549,664 B |
| Five ~1 MiB | 236,688 B | 105,824 B |
| 64 empty | 136,672 B | 169,792 B |

No reliable CPU change. The all-empty negative control shows that
stock Go sizes its initial I/O buffer to a small LimitedReader.
The fixed-buffer prototype is not selected as-is.

# LR896: Real append-only bytes favor stripes only under the right order and cap

The [Go module checksum database protocol](https://go.dev/ref/mod#checksum-database)
serves leaf record data in full and partial tiles. Fetch 36 public
responses from three fixed tile windows; verify each partial is
a byte prefix of the full tile. Construct six exact byte prefixes
per window by concatenating the same six full tiles and an advancing
last tile. The byte content is real and reproducible; these are
constructed history objects, not observed archive workload traces.
All source SHA-256 hashes and exact requests are in the receipt.

| Exact 32 KiB piece model | Sequential → width eight, storage entries |
| --- | ---: |
| 128 KiB pool, known append cohort | 195 → 49 |
| 128 KiB pool, all bodies in digest order | 195 → 98 |
| 1 MiB pool, known append cohort | 49 → 49 |
| 1 MiB pool, all bodies in digest order | 68 → 84 |

Cohort ordering is an upper opportunity when namespace provenance
is available; digest order is the more relevant verifier control.
The losing large-pool control rules out a blanket stripe default.
[LR895](../lr895/README.md) found no meaningful effect on curl
release history; [LR894](../lr894/README.md) verified the low-memory
aligned mechanism natively on structured pins. A native follow-up
should replay these actual append bytes and guard on overlap and
capacity, not on name similarity. Reproduce with
`python3 lr896/sumdb_prefix.py`. No timing or provider I/O claim.

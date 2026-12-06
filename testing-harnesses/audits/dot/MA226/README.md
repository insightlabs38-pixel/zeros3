# MA226: Bound native snapshot catalog read growth from the same file

**EFFECTIVE for allocation; selected audit patch.** On a large
catalog, repeated geometric buffers consumed more memory than the
actual descriptor bytes. After a 32 KiB probe, use the same opened
regular file's stat size as an allocation hint, clipped to the
existing read limit and to 32 MiB. The hint does not establish the
size of any trusted data. Original limit+1, EOF, CRC, keys, and
failure policy are unchanged. Do not retain larger scratch or change
the small page cache, the general bounded reader, or the file format.

A read-only micro screen (336 reads/decodes) and 144 real catalog
walks compared eager fstat, three prefix cutoffs and duplicate stock.
Eager fstat increased small-catalog heap; the 4 KiB prefix did too.
The broad screen's 32 KiB prefix cut the mixed catalog from 39.30
to 22.07 MB and the large catalog from 119.75 to 63.84 MB.

**Exact 32 KiB selection, 96 held-out actual catalog walks:**
| Catalog | Stock heap | Selected heap | Wall ratio | Stock A/A |
|---|---:|---:|---:|---:|
| Small | 1.755 MB | 1.755 MB | .990× | .972× |
| Medium | 3.211 MB | 2.715 MB | .876× | .947× |
| Mixed | 18.290 MB | 16.391 MB | .995× | 1.039× |
| Large | 73.452 MB | 48.057 MB | 1.042× | 1.057× |

The held-out large catalog saves 34.6% cumulative heap; its timing
does not separate from A/A. Cold-pool controls used warmed ext4
file data; these are not cold-disk latency, peak RSS, or storage results.
All projected catalogs and corruption diagnostics matched; the fixtures
are deterministic generated descriptors, not customer data.

15 focused native checks and 14 race checks passed, plus standalone build and vet.
The exact limit/reuse matrix and sparse 35 MiB file compare capped input
bytes at and beyond both the 32 KiB and 32 MiB boundaries. No whole
suite or cloud-storage claim.

Selected SHA-256:
`88a1744cae3ea49d426101377a77da406b95649d202eec5db54da6d27dbceec0`.
See [reproduction and gates](REPRODUCE.md).

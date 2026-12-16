# MA4306: pack-index scratch pays off beyond the sampler

Actual whole-repack comparison on the sealed mixed fixture, changing
only temporary index read/layout and duplicate-check scratch for
successive 32k–65k raw sample packs. All structural, checksum,
duplicate, basename and per-sampled-payload validation remain intact.
Three real reusable index loads matched the incumbent entry-for-entry.

Dry planning allocations dropped **9.03 → 6.29 MB** (−30%) in
both policy modes and page states. The normal full apply pair used
**77.66 → 72.99 MB** (−6.0%), selected the same pack, read the same
41,346 probe bytes and wrote 5,566,825 replacement bytes. Both
reclaimed the same 28,614,656 allocated ext4 bytes, matched pack
content and returned exact signed whole and range bytes on reopen.
Race repeated the exact application and scratch proof.

No established time improvement: warm/cold measurements have mixed
pair winners and the single ordinary apply moved 320 → 347 ms.
This is a temporary allocation reduction, not a cache or I/O policy
change. This run was instrumented; qualify the bounded clean patch
independently and do not stack the held sample-coordinate candidate.

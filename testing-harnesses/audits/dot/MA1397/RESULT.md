# MA1397: per-pack encoder-window scratch slabs

Experiment after MA1396. Reuse two window-local leases of 64 or 256 KiB to copy encoded output into disjoint regions, with ordinary individual clone fallback when a slab fills. Raw/uncoded records continue to own their original bytes. Scope is the ordinary writer (no delayed experimental emitter). All 36 reopened stores verified, with exact pack IDs and sampled objects.

| Shape | Stock allocated | 64 KiB | 256 KiB |
|---|---:|---:|---:|
| Compressible | 41.07 MB | 41.46 MB | 39.90 MB |
| Mixed | 40.25 MB | 39.88 MB | 39.80 MB |
| Incompressible | 37.48 MB | 37.55 MB | 37.47 MB |

The larger slab reduced median individual clones from 177 to ~89 in the compressible fixture and 89 to 5 in mixed. That did not give a reliable wall-time improvement (compressible 2/4 and mixed 1/4 for 256 KiB), and adds lifetime management complexity. Keep experimental; do not make it part of the small staging ownership patch.

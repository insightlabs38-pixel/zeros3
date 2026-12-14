# MA3190 · Exact-size page key reconstruction and slab-allocated leaf rows

Metadata decoding uses clone-and-grow for prefix keys, and one object
allocation per leaf. Compare exact allocation/copy of key bytes, one
value slab per leaf, and both together, with the separate hash-only
portable identity fix held constant. Branch allocations and current
namespace checkpoint callers should not change. Exercise actual
paged snapshots whose keys come from CMake, curl and libarchive, with
signed exact reply oracles. Measure opens, not just lookup. Recheck
namespace page shape/limits and portable frame tests under race. Keep
all existing CRC, SHA, format and key-order checks.

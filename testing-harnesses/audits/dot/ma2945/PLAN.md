# MA2945 · Can legacy grouping retire durable batches earlier?

Gate on MA2942's actual ext4 co-residency, not LR826 model ratios.
Keep the exact group-cut and append/fsync algorithm from MA2931.
After each group batch is written, synced and visible, retire only
its corresponding validated legacy files. Compare already-synced
batch unlinks with current whole-group migration and distinguish
per-batch directory syncs from one final sync per affected shard.
Stale/tomb-shadowed files still follow the existing safe final path.

The prototype deliberately retains the complete upfront validation
and frame list; it is a peak disk-headroom test, not bounded heap.
A later ordinary write failure may leave earlier equivalent copies
moved; both states must serve exactly and a reopened run must finish.
Measure actual st_blocks during co-residency plus directory fsync
counts and native clock cost, not filesize approximations. Keep the
legacy writer exclusion requirement; no format or default changes.

The arranged after-batch error and reopen is a filesystem recovery
check, not an abrupt power-loss proof. Before recommending a
change to the durable retirement point, also independently check
interruption before final directory sync and subsequent restart.

Interpret the result as a storage option only if the real wide
fixture at least halves temporary authority blocks, with identical
final trees and group writes. Compare actual directory sync counts
and paired elapsed cost separately. A material latency penalty may
be acceptable only for explicit low-headroom operation, not as a
blanket default. Retaining the frame vector explicitly rules out
claiming a bounded-memory migration.

# MA3670: count and reserve only after dense projection commits

Repriced the MA3650 bundle on the original byte-identical
many-key and wide-key clone seeds, changing only no-cutoff
result reservation. Before dense append growth, count the
remaining visible rows down a second cursor from the same
pinned immutable generation and overlay layers. The primary
cursor still validates and emits all rows.

Dense: 6.052 MB → 1.702 MB of plan allocation in every pair;
two stock medians 2.69–2.97 ms versus 1.32 ms (candidate
beats both in 2/3 pairs). This is also below the 4.16 MB
unchanged-owner allocation in MA3650's separate run on the
same seeds. Allocations in all-protected and both sparse
wide-key controls were unchanged, and their timings mixed.
Apply and reopen were mixed; no whole-command speed claim.

All 36 comparisons retained the exact same plan/retained
root/current-body digests and journal frame counts. Dense
allocates the same 331,776 physical bytes during the prune.
The size pass may reread pages when the namespace cache is
tight; MA3686 qualifies correctness with the cache disabled.
A separate large/tight-cache price comparison is warranted.

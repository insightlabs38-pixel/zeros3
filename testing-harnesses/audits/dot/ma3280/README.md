# MA3280: Allocate proof waiter state only on a real join

Use a nil pending-map value for a lone reader. Only an overlapping
proof creates waiter state. Publish verified bytes into the same
pool when completing the pending entry; a failed leader is not
cached and a waiter repeats the actual read. No change to full-body
hashing, pool lifetime, or storage format.

The forced eight-proof read reduced to one storage call and the
failed-leader recovery remained independent. Both normal and race
passed the owner's healthy/damaged full-proof controls and 96
applied receipts each. With four workers at 2 MiB, normal shared-pin
reads were 37/35 in duplicate-stock medians and 24 with either
flight variant. Race stock medians were 38/38.5 and both trials
were again 24.

With disjoint pins and a 256 KiB pass budget, normal one-worker
stock/eager/lazy/duplicate were 2,028 / 2,302 / 2,030 / 2,028
allocation counts, with the same 136 storage entries. Lazy clears
the eager bookkeeping penalty in that cell, but does not reduce
disjoint reads. The ordinary migrated graph still made 109 reads
in every arm at 2 MiB/four workers. Keep the successful-only
experiment, not a default, until the overlap/cost tradeoff holds
on natural mixed production-shaped stores.

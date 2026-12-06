# MA203: Single remote GET scheduling and contiguous page spans

Isolate always-spawn, inline-last, contiguous owned-page view, combined
and guarded inline only for one GET. Preserve each page's exact bytes,
error propagation, early publication, and scheduling of multiple GETs.
Measure small/cold, large contiguous and warm-fragmented paths on the
native reader with immediate and shaped responses. Stress the exact
same-source controls and an early-page waiter. Qualify current MA202
overlay against native offload, span and disk-cache tests under race.
The older four-way mechanisms were tested on MA201 before rebase.

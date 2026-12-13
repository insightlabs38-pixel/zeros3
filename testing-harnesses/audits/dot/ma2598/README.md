# MA2598: finish directory scan bounds on DF88's new holder-index engine

The exact DF88 section-2 preview already has a prospective
size window, bounded plan lifetime, and a new holder index.
Do not replace them with the earlier DF86 audit branch.
Two differences remain: stat is not a read bound while a file
grows, and after a failed source open the old path can outlive
the now-closed descriptor. Rebase only MA2587's expected+1
per-file scan and MA2581's coupled descriptor/path state
onto the owner-pinned preview. Keep DF88’s other sequencing,
commit shape, holder index, and solo policy unchanged.

Seven focused groups and three race groups passed on the pinned
owner preview. Patch preserves both existing version and holder
paths. No change to truncated-response settlement or replication.

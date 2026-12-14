# MA2976 · Bind exact full-digest rows to native DF92 inventory

Use the exact integrated DF92/93 engine, not a model of its
directory traversal. Preserve the existing map arm and test
a per-store experimental row inventory for canonical paths;
odd paths and manifests stay untouched. For each rotated shard,
convert the actual listing into exact sorted rows, represent
deletions with bits, and retain new keys in an exact delta map.
No published key identity or candidate order changes. Every
eligible path still goes through the existing lstat, age/live
checks and retirement machinery.

Native test: same 20,000-file ext4 tree, quiet and reclaim
traces, exact stock-versus-candidate path order, inventory
mode/directory summaries, fresh restart and an A/A arm.
Time a complete rotation separately from full discovery,
and sample post-GC memory. Then exercise DF92's existing real
scheduled/explicit/concurrent publication oracles with the
candidate active. Do not ship if rotation construction or
end-to-end cost erases its memory advantage.

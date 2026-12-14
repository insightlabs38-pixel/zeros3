# MA3321: Skip prune memo work only when no memo exists

Check the memo once at the post-prune defer, after all commits or
cuts, before extracting the digest slice. If present, take the
incumbent path, including its reload/CAS, copying, digest order
and accounting. A nil observation is a valid no-memo endpoint;
the memo is an optional closure cache, not the root inventory.
No frame, history, purge or checkpoint changes. Do not include
the MA3315 non-nil shortcuts: wide overlapping input cost more CPU.

Qualify original writer/checkpoint/replay cuts, a real resident
memo that must evict retired closures, serving-cache purge,
shared snapshot roots, exact inverse and both Linux targets.

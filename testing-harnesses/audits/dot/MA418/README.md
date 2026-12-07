# MA418: batch durable directory sync when disabling authority groups

**Native scope qualified; not selected.** Every replacement legacy record is still file-synced before rename. Grouped records remain authoritative while legacy names are created; sync each affected shard once, then sync the parent directory that names newly created shards, before clearing/unlinking the grouped log. The existing post-removal directory sync stays. No wire or feature-gate change.

For 1,024 native records across 249 shards, 1,026 explicit directory syncs became 252 and median elapsed fell 18.74 → 16.16 ms. The 24-record control used 26 explicit syncs in both lanes. Every record was byte-identical after closing and reopening. Injected shard and parent-sync failures preserved the group log and feature; old B8 refusal, native B9 lifecycle/mixed modes and DF45 passed. No process power-cut or multi-filesystem speed claim. These counts exclude the per-record file fsync, which is unchanged.

The instrumented candidate and native test files reproduce actual syscall counts/failures. The clean candidate removes only the hook, and needs a fresh exact-source race/static gate before selection. Base MA414. For the historical B8 test, provide local read access to Git commit 1e261c299e52478f736ba88b803c53eed8298489 and put the selected Go toolchain first on PATH.

The exact uninstrumented candidate was separately applied and passed native grouped lifecycle, mixed layout, grouped faults, concurrent grouping, old-binary refusal, DF45 and standalone vet. The injected shard/parent sync failures and explicit call counts were measured on the equivalent instrumented candidate. Both versions remain isolated; no default or wire change.

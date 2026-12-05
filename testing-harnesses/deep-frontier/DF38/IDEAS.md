# DF38 ideas (not done; candidates for later work, none authorized here)

- Online backup create: capture from a `serve` process via a snapshot pin instead of requiring a stopped store
  (today create takes the exclusive lock; serve and create are serialized).
- Subprocess SIGKILL and ENOSPC lanes for create/release. The crash tables use in-process panics at each
  transition, and the copy path's errors are unit-checked; a tmpfs-full lane was not run.
- `local` restore could drop the `remotemanaged` feature (the result has no remote), so old binaries could open
  it; kept for now as the conservative choice.
- Per-object protection on the remote side with object lock/retention, where an endpoint offers it, as a second
  line against a bucket-write adversary. That adversary is out of scope here.
- Merge of very large protected sets: sorting 3x10^6 73-byte entries takes ~2.7 s (E5). Sorting keys only, or a
  k-way merge of the already-sorted manifests, would remove most of it.
- Release a backup's root while keeping the artifact usable as a `local`-only restore, by recalling the bodies
  into the artifact first.
- Old-binary refusal creates an empty `LOCK` file before its feature check (DF37 behavior; harmless). The
  current engine could check features before creating it.
- TestP1B_CrashMatrix_ConcurrentGroups failed once in a loaded root run ("publication claims leaked", raw/p1b_flake.txt):
  a rare timing-dependent check in pre-existing CAS publication code, not reproduced in 660 reruns on DF38 or DF37.
  It deserves its own look (does a post-crash hook abort a cleanup defer before pubRegistry.release?).

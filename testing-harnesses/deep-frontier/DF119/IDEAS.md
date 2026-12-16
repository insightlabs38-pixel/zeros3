# DF119 ideas (beyond this batch; nothing here was built or measured)

- **Reflink reuse (FICLONE) instead of hard links.** On btrfs/xfs a clone would give each generation its own
  inode (no shared-inode edit coupling; blocks stay shared, so media damage still couples). This host's
  filesystem is ext4 (no FICLONE), so it could not be measured; the hash-before-acknowledge rule would not change.
- **Power-loss evidence for batched durability and the restore checkpoint.** All crash cuts here are in-process
  panics. A dm-log-writes replay on a disposable loop device would test fsync/rename ordering under reordering
  and torn writes; it needs block-device privileges this environment lacks.
- **Freshness-proof capture (F33 `-proof-age`) as an explicitly separate contract.** Would remove the
  GET-per-object cost of quiet generations, but needs a provider-independent way to bind a listing to bytes
  (F36: LastModified/multipart counterexamples, ETag is not SHA-256). Not a full-verify substitute.

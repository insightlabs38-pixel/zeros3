# MA3304: Keep rollback recovery within the manifest cap

[Runtime-only restore](../run-tools/DF97-98-RECOVERY.md) skips
overlay-only README/PLAN documents and redacted receipt archives.
All are still available at the branch checkpoint. It retains base
inputs, code, raw validation phases and completion markers; every
selected file still has its exact Git blob hash checked.

Pinned checkpoint: `6db28b3aed74171a65dfbc3b4222d7ff1e8e63c6`.

Full: exact Git-blob recovery: 973 files.

Runtime: exact Git-blob recovery: 897 files.

The ordinary and narrow checks made no network or workspace changes
except these local receipts. The cap of 1,024 applies to both modes.

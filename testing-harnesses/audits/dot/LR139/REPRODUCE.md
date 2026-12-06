# Reproduce LR139
Restore MA211 (../RECENT_DF45.md). Build the capture and generator
test files under code/, with pinned store_test.go and Go 1.27.
Create native LR137 J1 ext4 bases for 4096/16384 objects. For each
size and the six profiles, make a fresh scratch clone, set LR137_BASE,
LR137_STORE, LR137_PROFILE and LR137_SEED=43, and set LR139_EXPORT
to a separate empty subdirectory named <size>-<profile>.
Run TestLR139ExactPages to export the base and four verified V4
generation bytes and their native page directories, marked .v4
and .tsv. Leave LR137_EXPORT unset. Then run Python 3
code/extents.py <exports> <empty ext4 scratch>. It verifies the
input hashes, checks byte span equivalence, tries FICLONERANGE on a
temporary output and alternates full/copy_file_range reconstruction.
Each reconstruction fsyncs and compares all output bytes, recording
allocated st_blocks only after completion. Never pass a live store
to the offline trial. Compare with raw/extent.jsonl.

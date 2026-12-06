# Reproduce LR140
Restore selected MA211. Apply code/lab.patch with zero fuzz, or apply
patches/iterator-preview.patch for the exact MA10 recheck only.
Build Go 1.27 with pinned store_test.go and code/list_test.go.txt
renamed to *_test.go. Compile exact.test and use code/run.sh from ext4
scratch with adjusted core affinity. An actual published V4 seed
and one edited-overlay clone are reused across cases; no live store.
The bench checks the full lexical model for each mode and the original
scope/each page cursor outside the timing. See raw/summary.tsv or run
code/summarize.py against extracted receipt logs.
Concatenate panel.tar.gz.part-* in lexical order before extraction.

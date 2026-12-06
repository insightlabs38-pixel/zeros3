# Reproduce MA207
Restore MA205 using ../RECENT_DF45.md. Apply patches/selected.patch
with patch -p1 --fuzz=0 in a separate source tree. See code/journal.py
and group_phase_test.go.txt for alternate scanner variants (lab only).
Place native_open_test.go.txt in each native test tree under a *_test.go
name alongside the pinned root fixture tests. Build one binary per
variant with go test -c, use a real ext4 TMPDIR, rotate binary order,
and use the same generated grouped journal for all opens.
Native enrollment requires a nonzero store identity. Exact arguments
and settings are in the predicate/env reads of the two test sources;
reference outputs and the unsuccessful pilot are in raw/qualification.tar.gz.
Final expected source SHA-256: b55f3c2c330435fef9bcc17f694819bf5bc835637ad5d4dca7849bb0a34c9e5f.

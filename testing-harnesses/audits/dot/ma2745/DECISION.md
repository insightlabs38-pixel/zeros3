# Sparse authority-group rewrite memory

Current survivor slices can retain every complete victim file until
publication. Test one reused full-file scratch with a compact copy of
the deciding frames before the next victim. The final victim may
remain aliased; full scans, frame checks, winner/tomb choices, lock
boundaries, append ordering and durability are unchanged.

Compare 10% and 62% older live-record controls (the recorded result
includes their actual different frame sizes and new tombs), six
balanced pairs each. Require identical compaction report, full group
file hashes, and every current record or retirement after reopen.
Sample GC-normalized live bytes just before append in separate
untimed lanes; do not fold a forced GC into runtime evidence.
No whole S3 performance claim from this record-file fixture;
qualify any selected change against real B9 lifecycle and race tests.

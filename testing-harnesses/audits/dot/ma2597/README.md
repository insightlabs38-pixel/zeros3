# MA2597: one source changes during failed shared upload

A signed directory window pre-scans two files. Let its first
bulk upload arrive, then truncate the first file when the next
bulk upload fails, so recovery runs after the original scan's
identity no longer names the local file. Require the prior
destination to stay intact, the unchanged sibling to sync
correctly, and the reported bytes and chunks to describe only
successfully committed objects. This controlled local reliability
check distinguishes a stale recovery plan from HTTP loss alone.

Both repetitions on the source-pinned owner preview committed
the empty replacement (two versions of a; its sibling was exact).
Each run then reported -1 reused chunks, 6 missing occurrences
against 5 total, and 278,738 bytes uploaded against 262,144
logical bytes. The stock owner accounting holdout still passed.
The failing assertion receipts are intentional. This is an
injected, rules-based local source mutation during upload recovery.

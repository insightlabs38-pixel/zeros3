# MA2901 — Reuse typed frame rows independently of the raw reclaim buffer

MA2893 proved bounded raw-buffer reuse with owned survivor bodies
in real compaction. The native frame scan still grows a temporary
typed entry slice per victim. Price a reused typed scratch slice
after the owned survivors are dispatched from the scan. Exact
row validation, checksums, old-frame membership and attached body
ownership stay unchanged. Compare it against the already optimized
raw-buffer kernel rather than crediting the earlier improvement.

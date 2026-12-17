# MA4598: reuse the local image verifier's copy scratch

The independent verifier walked 513 actual files, including a
sparse control, and covered 12,572,456 logical bytes. Four ordinary
checks allocated about 4.16 MB apiece stock versus 0.495 MB in the
buffer-and-hasher reuse trial. Allocation calls moved approximately
6,722 to 5,185. Timings overlap; this is not whole backup/restore
latency or physical I/O evidence.

Normal and race matched exact verified file coverage, including
sparse logical bytes, and rejected an intentionally wrong local
file in both arms. The limited input length and complete SHA are
unchanged. No remote-provider behavior or authority change.
MA4626 is the separate clean qualification paired with the
independent consumed-inventory identity guard.

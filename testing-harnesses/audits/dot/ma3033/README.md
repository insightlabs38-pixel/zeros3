# MA3033 · Standalone verified bundle reader and planner

[sealed-df9293-bundle-reader-and-planner.patch](sealed-df9293-bundle-reader-and-planner.patch)
applies to DF92/93 close `619728c8156c3cf814211c0eee9e356c83e35194`
and supersedes standalone MA3010 rather than stacking stamps.
The bounded chunk accumulator keeps real occurrence counts and
the same canonical order. Lazy payload diagnostics preserve
the exact truncation and non-EOF behavior. No manifest, record,
payload, footer or EOF proof was removed. No format changes.

MA3031 matched 72 native verifier reports and saved 2.2–2.3 MB
in shared full/delta. MA3032 matched 72 more reports, saved
1.3 MB and 11% CPU in mostly unique full verification. These
are separate experiments and are not added as a speed claim.

All 11 focused and 11 race groups passed, including seven
exact payload read/error checks, reader pipeline order,
canonical verification, full/delta restore and DF92/93.
Exact reapply and both Linux builds passed.

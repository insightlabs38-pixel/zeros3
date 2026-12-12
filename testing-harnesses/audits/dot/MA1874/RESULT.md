# MA1874: Whole-object Verify ordering reduces pack opens, but not CPU reliably enough

Pinned DF79; 18 complete Verify reports and 54 signed readbacks match.
The prototype sorts the whole-object phase by each object's first pack.
In the interleaved fixture, worker open attempts fell 384→93 and overall
median CPU 93.71→90.58 ms; in the split fixture 1152→247 and
99.02→97.52 ms. Grouped control stayed at 95 opens (89.01→86.80 ms).
These are worker open attempts, not system-wide file opens or device I/O.
The native CPU benefit was only 1–4%; no clean patch selected.

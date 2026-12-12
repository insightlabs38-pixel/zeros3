# MA2046: coalesce cold remote-cache clients by store
DF80/DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`;
patched engine `23954cf6e9f315741b25e79bc3aad6fa062dda08`.

An existing remote client still returns via the original map fast
path. An actual miss and close share one of 64 root-derived stripes.
This stops redundant cache scans by concurrent first reads of the
same store, while unrelated roots can initialize independently.
No request, cache admission or default size changes.

The preceding controlled MA2043 signed fixture replaced 2–3 cold
cache opens with one. It did not show a consistent wall-time win.
Clean tests use concurrent first lookups into two roots over two
reopen epochs, exact object reads, bounded disk pages, and ordinary
offload/reopen behavior. Five focused, four race checks and both
Linux builds; regenerated source stamp on the pinned base.

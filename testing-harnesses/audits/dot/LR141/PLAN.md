# LR141: Local result materialization versus per-entry allocation
Use native flat and folded LIST plus published checkpoint and edited
overlay lanes. Compare request-owned batches of fully decoded persisted
objects and defer batch allocation for small pages. Keep all fields,
ordering, cursors and correctness; overlay pointers remain immutable.
Check retained result ownership across many independent requests/close.
No manifest/auth, wire, or persistent format change.

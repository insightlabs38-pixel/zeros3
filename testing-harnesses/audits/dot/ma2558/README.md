# MA2558: bound worker-local reuse of completed SHA states

Compare a new SHA state per proof to resetting one completed
worker-local state. Both arms use the same digest scratch and exact
ordered byte inputs. Vary in-flight roots per worker from one to 8,192,
to quantify where state reuse actually saves allocations versus
keeping a pool for no benefit. This is a method control with short
buffers, not actual whole-Verify timing. A native follow-up must
test retaining at most one state per worker and both error and
normal release without changing verification output.

All 36 arms matched SHA-256 output. At 8,192 roots, serialized state
turnover allocated 416 B versus about 1,048,864 B; width four
allocated 786,848 B. At width 8,192 all arms allocated 1,048,864 B.
These are method bounds, not end-to-end improvement. MA2468 already
found no consistent native total cost gain from a wider free list.
No promotion based on these method receipts alone.

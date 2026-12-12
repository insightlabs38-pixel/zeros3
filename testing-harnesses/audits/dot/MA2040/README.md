# MA2040: bounded eviction batches for prior-process cache files
DF80/DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Patched engine `19460cb2a988f76bd7d391a06b8291121235e2d2`.

When no tracked victim is left, select up to 64 old cache files
from one sorted directory snapshot. Re-enumerate between batches.
Preserve tracked-file priority, the keep exclusion, allocation
charging, and cache contents. A failed removal does not count
toward reclaimed bytes. No file format or capacity default change.

Native ext4 tests verify exact survivor files and charged bytes
at 320/1,024 files including tracked-first behavior, normal reap
and a local failed-removal fixture. Five focused, four race checks,
both Linux builds and current producer identity. The MA2037 2.6 s
to 15–17 ms result was a stable-directory benchmark using one
full batch; this patch deliberately uses bounded batches instead.
No end-to-end serving latency or concurrent-directory snapshot claim.

Independent from MA2035's tracked-file list and MA2036 portfolio.

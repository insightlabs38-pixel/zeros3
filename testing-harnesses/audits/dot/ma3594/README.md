# MA3594: preflight 32 preserves the useful wide lock win
Keep part identity/ETag checks in request order and size
checks after all identity checks. Compare repeated stock,
detach-all, preflight 8 and preflight 32. Forced short
signed complete/replay/racing replacement all exact,
normal/race; wide numbers are isolated method samples.

On 10,000 valid parts, 32 preflight holds the lock 139 us
vs two stocks 521/547 us and pure detach 135 us. At 2,048
valid, 24 us vs 93–97 us. The 10,000-part bad-first falls
from pure detach 122 us to 16 us, in the 16–21 us stock
range. For 512/2,048, an error on entry 32 returns near stock
only with preflight 32. The 10,000 entry-32 timer is noisy
(including the stocks). Keep candidate staged, not promoted;
MA3606 prices eliminating even the early wide slice allocation.

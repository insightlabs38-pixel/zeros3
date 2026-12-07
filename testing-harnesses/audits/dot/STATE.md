# Audit checkpoint
- Owner: bbb4cf9ed8a0f4d4be4418a7; heartbeat 2026-12-07T05:18:34Z; lease until 2026-12-07T06:03:34Z.
- Selected engine MA344 on closed DF48: 5912042e68b3c92e91ccd3535fd81c483f7fc8e947170f7343b73dba502f35c4.
- MA344 shares exact ordinal flags and avoids dense pointer allocation only until first positive closure, saving 260KB per warm mark at 32768 roots without representations.
- LR187 exact packed accounting intersection reverses the driver for sparse live marks; native after-prune subphase 3.86ms to 49us, engine unchanged.
- MA345 preserves two exact boundary-growth patches with no default due to narrow resource savings and mixed timing.
- MA346 verifies candidate/report/rewrite parity on the native pruned store, and tests the on-disk fallback.

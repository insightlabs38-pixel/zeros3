# MA3073 · Native namespace-page read accounting for declared long sweeps

Advance LR847's guarded admission experiment only at the namespace page
boundary. Build real CRC-checked ext4 pages with the exact DF94 table writer,
public release-tree filenames and synthetic metadata rows. Compare ordinary
sharded LRU, a scan-head-only policy, and the same policy enabled only when
the caller's declared span exceeds the entire cache charge.

Keep every page read/validation mandatory on misses and compare each returned
page to independent exact bytes. Compare fit, repeated oversized, and
rotating spans at bounded cache sizes. Report logical page-read bytes
and foreground misses separately, not physical device latency, payload
serving, or default adoption.

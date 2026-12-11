# MA1216: keep a failed probe frame within its synchronous fill

The independent patch reuses disk-probe storage only after misses.
Successful pages take ownership before the next probe; short tail,
CRC, fall-back reads, eviction, accounting and the signed origin
requests retain the existing semantics. No negative lookup shortcut,
shared pool, write-frame change or cache policy change.

MA1204 measured lower allocation counts and identical origin bytes
on signed sparse-seeded reads; MA1209 isolated large allocation savings
when a file had holes, with dense and missing-file controls unchanged.
Do not infer remote latency from the local probe kernel.

Eight groups passed in both normal and race, including 108 exact
signed seed/cold/warm/disabled replies per run, successful-hit buffer
ownership with a short slot, DF22 offload/read/recall/collect, DF23
restart/eviction/torn/ordinary corruption recovery, and producer
identity. Standalone patch reapplied with zero fuzz and producer keys
unchanged. Linux amd64 and arm64 built; no ARM execution. Keep it
separate from the qualified MA1208 write-frame patch.

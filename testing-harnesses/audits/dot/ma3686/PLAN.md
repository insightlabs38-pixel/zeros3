# MA3686: clean bounded capacity for projected retention plans

Compose MA3620's exact selection, MA3644's pinned projection,
and MA3670's no-cutoff capacity estimate. Do not include
scratch or write/apply changes. Keep the count pass optional
and never use it as a validation or retirement decision.
Verify native history spanning checkpoint and overlays both
at default cache size and with the namespace page cache
disabled, against the original full-row plan. Normal/race,
journal unchanged, replay tests, producer stamp, and both
architectures. No throughput claim from these correctness
tests; time and physical I/O under real cache pressure are a
separate follow-up.

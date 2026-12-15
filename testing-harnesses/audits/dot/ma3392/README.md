# MA3392: production-floor qualification of multipart-only byte debt

MA3386 stock left 121,649 bytes after an 8 KiB test trigger, while
the post-apply check left 4,931 bytes. Keep this exact scope (upload
create, part replace, abort) separate from busy-checkpoint rechecks.
Use the real 16 MiB floor, valid short metadata, and a retained
part beside many create/abort pairs. Prove adopted and full replay
equal, active/aborted session retention and deep readback, plus
existing checkpoint cuts, races, exact forward/inverse and builds.
Do not raise limits or change synchronous acknowledgment.

## Verified DF104/105 patch
At the default 16 MiB debt floor, 9,252 valid create/abort pairs
added 17,041,073 bytes to the journal. The published generation
left 239,526 B uncovered (261,549 B under race). The surviving
part and prior object remained exact through adopted checkpoint,
independent full replay and deep verification. Six ordinary and
six race groups, existing checkpoint cuts and multipart-page
reconciliation, and both Linux cross-builds passed. Patches apply
and invert with zero fuzz. MA3400 measures the same default-floor
workload on the unmodified baseline; this fixture reports replay
bytes, not whole-open latency or foreground cost.

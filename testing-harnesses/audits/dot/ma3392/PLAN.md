# MA3392: production-floor qualification of multipart-only byte debt

MA3386 stock left 121,649 bytes after an 8 KiB test trigger, while
the post-apply check left 4,931 bytes. Keep this exact scope (upload
create, part replace, abort) separate from busy-checkpoint rechecks.
Use the real 16 MiB floor, valid short metadata, and a retained
part beside many create/abort pairs. Prove adopted and full replay
equal, active/aborted session retention and deep readback, plus
existing checkpoint cuts, races, exact forward/inverse and builds.
Do not raise limits or change synchronous acknowledgment.

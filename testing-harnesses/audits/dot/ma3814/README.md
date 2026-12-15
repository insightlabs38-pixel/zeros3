# MA3814: structural base break-even and warm-cache hold

CARv1, CARv2 and flat TAR exact in ordinary and race; stock really
materialized on cold reads and separately primed the opt-in decoded
cache for warm controls. Same source, request context and exact bytes.

- Selective one-read cold: CARv2 logical component bytes 2.151 MB to
  0.033 MB; TAR 3.886 MB to 0.030 MB, all five pairs faster.
- Cold TAR walked the full object using 64 KiB requests: 3.886 MB
  to 10.601 MB and median 1.19x time; one candidate win in five.
  A single near-whole read fetched the same 3.886 MB and was faster
  in this fixture, so request count/type matters as well as total bytes.
- Resident stock used zero additional fetched component bytes for all
  shapes. Unguarded native seeks fetched again and lost all warm
  elapsed pairs in all three families. Cache flow is not physical I/O.

Hold blanket MA3810 use on the default; retain it as verified selective
source/patch evidence. MA3844 stages independent top-level intent and
already-resident exact decoded body guards; no admission changes.

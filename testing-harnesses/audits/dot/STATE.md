# ZeroS3 Dot research state

- MA59 ACTIVE, owner 399af230379ff54117d3921860eab6cf, lease through 2026-12-05T12:57:46Z.
- Four local read-recovery cases match the healthy graph after the fix; both parallel delta and sparse reuse had cached a false empty option. Focused DF24/DF32 and compiled native test passed.
- Native phases: no repeated ordered multi-base tuples in 277 text builds; 26/276 binary, 3/352 ladder. Warm region emits no new trials; warm sketch still emits 6,062 on text-wide. Verify a whole-refinement reuse prototype and separately examine window trim and cache writer lifetime.

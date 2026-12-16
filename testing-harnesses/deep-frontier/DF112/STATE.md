# DF112 state

- Owner token: df112r-90ea398743ef (recovery owner, sequential DF112->DF113->DF114 assignment; prior token df112-c3728111f48b,
  lease expired 2026-12-16T03:46:52Z, its session idle since 02:53Z on a usage limit).
- Baseline: research/next aad58753eed8bee18da5e77d9fccb7a55d18a853 (DF110_COMPLETE DF111_COMPLETE DF110_DF111_INTEGRATED).
- Lease: active, expires 2026-12-16T07:47:40Z (UTC).
- Last checkpoint: native comparison done (raw/native-*.tsv): kind-16 splice over XD-delta deep bodies is the
  native long-range layer and beats arm L's modeled bound on storage; object delta beats depth-1 arm L on SQLite;
  zstd SST admission bound kept (raised: 16.2 vs 22.3 MB but whole reads 1.19 s vs 10.8 ms).
- Remaining work: README, IDEAS, DF113 interface notes; DF112_READY; release lease.

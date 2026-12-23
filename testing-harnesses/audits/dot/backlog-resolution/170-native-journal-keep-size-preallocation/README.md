# 170: Native visibility journal KEEP_SIZE preallocation economics

F22-I002. Exact DF139 owner 8c8941471b643db3f833a6246fb3f0795041c396 / engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. The original audit proposed pre-sizing visibility.log to reduce allocation/write overhead but worried about zero-tail replay. Test-only Linux FALLOC_FL_KEEP_SIZE creates allocated extents beyond EOF without changing logical size or frame/sync semantics. Applied once immediately after bucket creation to the owned temporary store's journal file, 8MiB aligned reservation. No native defaults or durability barriers changed; current group/publication unit logic untouched.

Native actual 1,024 small 1KiB PUTs of real CLDR/CRD bytes across32 overwrite keys, two rotated pairs per default/J2 journal and ext4 workspace vs tmpfs. Measure PUT wall/CPU/latency and process write_bytes, charge full physical reservation. Clean close/reopen, same logical extent, 32 further writes; exact native 32 historical versions per key and current bodies, deep store verification.

| Filesystem / journal | Old→reserved PUT wall ms | Old→reserved process write bytes | Old→reserved journal allocation |
|---|---:|---:|---:|
| ext4 / default | 1064→1093 | 5926912→5926912 | 204800→8396800B |
| ext4 / J2 | 2453→2068 | 10420224→10418176 | 856064→8396800B |
| tmpfs / default | 24.25→25.79 | 0→0 | 204800→8392704B |
| tmpfs / J2 | 25.10→21.06 | 0→0 | 851968→8392704B |

J2 faster in this small two-pair panel (ext4 -15.7% median wall, tmpfs -16.1%), default no meaningful improvement. Physical allocation 41× default, ~9.8× J2; reservations persist on reopen, no write_bytes saving in actual native ext4 default and 0.02% J2. Allocation cost is real, not zero due to KEEP_SIZE. No filesystem power-loss claim; normal native journal proof/reopen all16 lanes passed. Actual per-operation p50/p95/p99 and reservation cost in raw.

Held general default. A proportional reservation (e.g. only on sustained large J2 journals) needs representative storage allocation and sustained-write tail evidence. Do not change logical EOF, truncate old journal bytes, weaken fsync or propose reuse of visible journal history. Current logical sealing/recovery path unchanged. Reproduce Go1.27, GOMAXPROCS=2, ZEROS3_LZRC131_ROOT and TestBacklogJournal170; one owned workspace and tempfs control. No cumulative.

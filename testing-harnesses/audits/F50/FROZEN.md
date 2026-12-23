# F50 frozen plan (written and pushed before any held-out data was cloned or built)

Pin research/next f668c4923 (engine blob 3d05fc61). Candidate = pin + patches/0001-0003 (f50-cand 39a322d74, engine blob
0993191b). Lab arms that do not use snapshot groups run the candidate binary; the group adds a route and changes no other
path (dev A/A of pin vs candidate below). One 4-core VM, loopback, one run at a time, GOMAXPROCS=4. Not distributed:
separate processes and directories on one host and disk are not independent failure domains.

## Held-out inputs (fixed now; built after this file is pushed)
- HB, authentic branch families, bucket per release branch, 8 versions each from the newest 200 first-parent commits
  (code/gen_hist.py, LAST=200): redis/redis 8.0, 8.2, 8.4, 8.6, unstable; nginx/nginx stable-1.24, -1.26, -1.28, -1.30.
  One spec, ho-branches (9 buckets).
- HT, no-overlap control: redis unstable, nginx stable-1.30, curl/curl master (same generator), spec ho-tenants.
- SYNTHETIC: ho-small-uniform, ho-small-zipf, ho-large: the dev shapes (20,000 x 4 KiB over 16 buckets, zipf 1.2; 48 x 16 MiB
  over 8 buckets) with seed 2 instead of 1.
- Content-affine map for the p4aff arm: `placement.py --emit-map 4` (sketches only, k=256, slack 0.3) on the chunk sets of
  the round-0 p1 store of ho-branches; computed once, then used unchanged.

## Arms (code/drv/sweep.py; 3 rounds, arm order rotated per round; p1aa is an A/A repeat of p1 in the same round)
p1 one owner; p2, p4 owners by bucket hash; p4aff owners by the content-affine map (ho-branches only); p1ref one owner +
fixed-leader majority reference log (2 followers, leader fsync + 1 follower ack, ~160-byte records); p1pay the same log
carrying whole bodies. Concurrency 32. Every acknowledged PUT is read back exactly after a restart (verify).

## Hypotheses and bars (scored on held-out only; medians of 3 rounds)
- H1 one host: p4 server CPU per op >= 1.2x p1 on both small workloads, and p4 ops/s <= 1.05x p1 on every workload.
- H2 logs: reference-log bytes per op <= 5% of payload-log bytes per op on every workload; p1ref keeps >= 70% of p1's ops/s
  on ho-small-uniform and ho-branches; p1pay ops/s <= p1ref ops/s on every workload.
- H3 duplicates (chunk oracle, before compression): ho-branches bucket-hash P4 duplicate fraction >= 10% and affine-sketch
  P4 <= 0.5x bucket-hash; ho-tenants bucket-hash P4 <= 1%.
- H4 settled bytes (gc, compact, repack per store): ho-branches p4aff <= p4, and p4 >= 1.1x p1.
- H5 snapshot groups (synthetic cross-bucket writer, code/engine lab, 5 rounds): 0 inconsistent group pairs out of >= 1000;
  separate snapshots reported.
- H6 recovery on ho-branches (P4, 1 round each): kill (SIGKILL, restart 1 s later), move (DF142 handoff to a new directory),
  follower loss (p1ref): every acknowledged write exact; non-victim partitions keep >= 50% of their pre-fault rate during the
  outage; cross-partition cuts (per-bucket and group) check and restore exactly.
- Reported, no bar: metadata bytes per version (journal, manifests), settled-byte decomposition, cut pauses, p99.

## Dev evidence that set these (raw/dev)
Sweep: 75 runs, all exact; A/A 1.5-4.2% (ops/s). p4/p1 ops/s 0.90-1.00, CPU/op 1.45-1.49x on small; settled p2 +31%,
p4 +47%, hand affine map +20% on dev branches (zlib, libuv). Ref log 157-182 B/op, -20% ops/s small; payload log -41%
small, -57% large. Chunk oracle dev branches: hash P4 19.5%, affine 9.2%, P2 15.2% vs 0.2%. Group vs separate 0 vs 28.3%.

## Not claimed
No consensus, election, membership change, network partition, power loss, independent host or real provider. The log arms
measure a steady-state floor with a fixed leader; one-host throughput says nothing about separate hosts' capacity. No final
DF gate, broad race or full qualify.

# DF141 frozen plan (written before any held-out store was built)

Candidate: research/df141 engine at the commit that adds this file. Geometry chosen on dev stores only (lua, libuv, zlib, pg, a synthetic
seed 1; the first three were F47 held-out data and count as dev here): local k = the cheapest of 1..min(16, max(2, size / 512 KiB)), m = 2,
16 KiB slices, page-aligned columns; domains k = domains - m.

Held-out stores (code/trials.py, built by the pin with F47's lab builder: 4 seals a step, keep 3, snapshots):
- ho-redis: github.com/redis/redis tags 7.0.0 7.2.0 7.4.0 8.0.0, every file (REAL).
- ho-syn2: F47's own held-out SYNTHETIC family, seed 2 (800 objects, log-normal median 256 KiB, 10 steps).
- ho-series: SYNTHETIC current-format data, code/mk_series.py seed 7: numeric grids, float series, CSV, JSON records, logs; 4 versions.

Arms: zspar1 (pin `pack-parity`, installed only on the packs hit: its best case); new (local, defaults); peer (pin: scrub, record repair,
content repair, quarantine, from a whole copy on loopback); d3 (2+1), d4 (2+2), d6 (4+2), and the strong copies c1 (1+0), c2 (1+1).
Damage: sec8, sec32 (random 4 KiB pages over all pack bytes), burst256, burst1024 (one run, pack picked by size): seeds 301, 302 for
zspar1 and new, 301 for peer. loseall (every pack file and m random domains): seed 301 for d3 d4 d6 c1 c2.
After every repair the pin runs `verify -deep` and every current, retained and snapshot root is read against the build oracle.

Bars:
1. Each local trial ends as code/geometry.py predicts for its damage (exact, or reported unrecoverable with the pack left as it was). Every
   loseall trial is exact.
2. Model, 400 seeds: `new` repairs at least the share ZSPAR1 does in every (store, damage) cell; allocated bytes at most 1.15x ZSPAR1's.
3. d3, d4 and d6 cost at most 1.05 x (k+m)/k of pack bytes, less than copies of equal guarantee (c2 for m=1; three copies for m=2).
4. Encoding: at least 250 MB of packs per CPU second on ho-syn2, 200 on the others. A store without PROTECT.json: maintenance CPU
   within the A/A spread of the pin.
Reported without a bar: repair time and bytes read, RSS, foreground latency beside a sync.
Domains are directories on one disk: this shows the mechanism, not availability.

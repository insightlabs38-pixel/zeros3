# F47 frozen plan (written before any held-out store was built or measured)

Pin research/next 16e2c009 (engine blob ca0edac9). Candidate: the pin plus pack protection sets (section 18,
code/zeros3_protect.go.wip at freeze; dev changes after this file are listed in README as amendments).

## Held-out workloads (fixed now; data prepared, nothing built or measured)
| name | source | build |
|---|---|---|
| ho-libuv | github.com/libuv/libuv, 30 evenly spaced first-parent commits (gen_hist.py) | keep 3, seals 4, snapshot every 5 steps |
| ho-zlib | github.com/madler/zlib, 30 first-parent commits | as above, plus history offloaded to a lab remote (remote-represented packs) |
| ho-pg | github.com/postgres/postgres tags REL_15_0 .. REL_17_4 (10 tags, tag_hist.py) | keep 3, seals 4, snapshot every 3 |
| ho-libuvdb | one SQLite page image per libuv version (mk_db_hist.py), a single large record history | keep 3, seals 1, snapshot every 5 |
| ho-zlibauth | ho-zlib under ZEROS3_G1_RETIRE_ALL=1 (authority bodies with bases) | map and placement only |
| ho-syn | SYNTHETIC, labelled: 800 objects, log-normal median 256 KiB, sigma 1.2, cap 48 MiB, 10 steps, modify 0.15, delete 0.05, add 0.05, seed 2 | keep 3, seals 4, snapshot every 4 |

Dev (used for design and selection): lua, luadb, luaauth, syndev (SYNTHETIC), git tags v2.40.0..v2.48.0.

## Arms (unchanged from dev)
none; zspar1 (existing `pack-parity` sidecar per pack); peer (incumbent full procedure: scrub, scrub-report record
repair, content repair from a whole peer copy, operator quarantine of packs whose layout is unreadable, rerun);
L8m1 and L8m2 (candidate local mode, 64 KiB slices); L8m1s16384 (whole-column control: one slice per column);
D3k2m1, D4k2m2, D6k4m2 (candidate domain mode over 3, 4, 6 directories).
Damage: sec8, sec32 (random 4 KiB sectors over all pack bytes), burst64/256/1024 (KiB, contiguous zeroed run in
one pack), lose1 (one pack file), loseall+dom (every pack file and one protection domain). Seeds 201..205.
Every trial: fresh copy, damage, repair, the pin binary's `verify -deep`, then every live root read and checked
against the build oracle (SHA-256 computed from the source files). Exact = both.

## Hypotheses and bars (scored only on held-out)
- H1 geometry: candidate L8m1 overhead (columns + catalogs) <= 0.13 of pack bytes on every held-out store with
  packs; ZSPAR1 overhead >= 0.20 on every store whose median pack is below 8 MiB.
- H2 local damage: L8m1 exact count >= ZSPAR1 exact count in every (store, damage) cell; L8m2 >= L8m1 in every
  cell and exact in every sec8, burst64 and burst256 trial; no refused repair changes a byte (checked by tests).
- H3 partial repair: median helper bytes with 64 KiB slices <= 0.25x the whole-column control for sec8, every store.
- H4 peerless loss: D3k2m1, D4k2m2 and D6k4m2 exact in every lose1 and loseall+dom trial; the incumbent needs
  the whole peer copy (1.0 extra) for the same cases; candidate domain overhead within 5% of (k+m)/k.
- H5 lifecycle: with sets maintained by online maintenance over the held-out histories, set bytes written per
  final pack byte <= 0.2x the copy baseline's writes (pack bytes born) for L8m1, and protection I/O per final
  byte below F37's lowest measured pack-keyed cross-pack figure (27.9) on every store.
- H6 closure-aware protection (model on real closures): at equal extra budget, fanin+1 loses fewer mean roots
  at f=m+1 than every random+1 seed and largest+1, n=8 k=4 m=2 and n=12 k=4 m=2, every held-out store with >= 8
  packs; closure-weighted repair order has lower exposure than id order on every such store.
- H7 no regression: with no PROTECT.json the candidate passes the same focused suites as the pin (repair, scrub,
  parity, maintenance); an online pass with protection reports its added cost.
A/A: the pin binary's verify of the undamaged copy and the incumbent peer arm repeated (A/A rows in raw/).

## Not claimed
No independent failure domain exists here: domains are directories on one disk, so every cross-domain result
is a lab of the mechanism, not of availability. Probabilities are not estimated; the placement model counts
failure sets exhaustively.

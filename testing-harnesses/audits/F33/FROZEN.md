# F33 frozen evaluation rules

Frozen before any scored run. Everything earlier (tags `dev-*`) is screening and is not scored.
A change after this commit is listed in README under "post-freeze" with its reason.

## Binaries and inputs
- Incumbent `zeros3-pin`: research/next 9bbd2c9effb105864808a303958a8ee83587a633, go1.27.5.
- Patched `zeros3-new`: pin + `patches/f33-recovery.patch` (engine commit of this freeze).
- Families (code/gendata.py, seed 33): **dsrc** (dev; Go source tree g0, g2 = 107 edited, 21
  added, 21 removed files, g3 = next Go release) and **hpy** (HELD OUT; Python stdlib g0, g2 =
  7/1/1, g3 = next Python release). hpy data and its fixture were generated before the freeze;
  no chain has run on hpy before the freeze.
- Shapes: TIER=1 (between generations: gc, compact, move cold, offload) and TIER=0 (gc only;
  new generations stay local and loose).
- Remote: owned `zeros3 serve` behind netproxy, 20 ms RTT, 200 Mbit/s each way. Loopback only.

## Arms (code/matrix.sh), 3 rounds, order rotated per round
- `inc`: incumbent binary and commands (DF38 `remote backup create`, full verify, restore).
- `aa`: patched binary, incumbent commands (A/A: the patch must be inert when unused).
- `new`: patched binary; B0 `-proof`, B1..B3 `-base <previous>`; `-sync-workers 8` on create
  and restores; verify V3 full plus V3P and restore R3R with `-proof-age 24h`.
Steps per chain: B0 (s0), B1 quiet, B2 (g2), B3 (g3 + prune keep-last 1); V3 full verify,
R3R reader restore, T3R serve + first verified GET of a g3 object, R3L local restore, D3L deep
verify, REL release b0..b2, COL collect grace 0, V3b verify b3 after release.
Plus `sweep.sh` (dsrc, TIER=0): reader restore of the new arm's b3 with -sync-workers
0,1,2,4,8,16, 3 rotated rounds.

## Correctness gate (must hold in every scored chain, all arms)
Every step rc 0; T3R digest equals the source file's; D3L: journal ok, 0 missing/corrupt/
invalid, no issues; V3b passes. One failure in any arm is reported as a failure of that arm.

## Hypotheses and decision rules (fixed)
- H1 quiet backup B1 (new vs inc): device writes <= 5 % of inc, remote GET payload 0, wall
  median <= 50 % of inc.
- H2 changed backups B2, B3: new writes <= inc; remote GET bytes only for objects without a
  young proof (B2: 0 in TIER=0; B3 TIER=1: only the new packs).
- H3 artifacts for the 4-generation chain (du, links once): new <= 60 % of inc in TIER=1.
- H4 restore R3R wall: new < inc in every round of TIER=0 (batched fsync + proof restore).
- H5 A/A: aa vs inc byte and request counts equal (+-1 % for writes), wall medians within 10 %.
- H6 sweep: report the curve; the chosen default is the smallest worker count within 5 % of the
  best median (no gain threshold).
Wall/CPU comparisons are claimed only when the three new rounds are all below the three inc
rounds (no overlap); otherwise "no measured difference". Bytes and request counts are
deterministic and compared directly. Distributions are reported as median [min..max].
Held-out hpy results are reported whatever they show.

## Not covered (stated in advance)
Process-kill crash points (hooks, panics) stand in for crashes; no power-loss or block-level
reordering evidence is collected (no privileged block devices). Real cloud providers are not
used; LastModified and listing semantics are those of the owned ZeroS3 remote.

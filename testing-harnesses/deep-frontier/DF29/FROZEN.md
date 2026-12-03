# DF29 frozen rule (committed before any holdout lane is built)

Candidate: `zeros3.go` at the commit that adds this file. Delta frames try LZRC on the winning frame
program (xd envelope v4, store feature `xd4`) for every policy tier except hot and warm; control is the
same engine with `noLZRCFrames` (the DF25-DF28 default: DEFLATE frames). Lanes: DF25 harness, profiles
mixed and archive, then `DF25/cold.sh` (cold tier, LZRC 64 KiB records). Families: DF25 panel.
Dev: ts-js, ts-tgz, grep-tar, grep-txz, mime-json, mime-tgz, mime-sqlite, yq-elf, ctl-rnd.
Holdout: can-json, can-tgz, can-sqlite, sed-tar, sed-txz (bb-elf: egress blocked, NOT RUN).

LZRC frames stay the default when, on dev:
1. every lane verifies (deep verify in the harness, `verify` after cold recode);
2. no family's cold allocation grows by more than 4 KiB against the control;
3. total cold allocation of the families where the control publishes deltas shrinks by at least 1%;
4. optimize CPU is at most 1.5x the control in every family;
5. signed reads (TestDF29Signed, archive lanes): whole-object p50 at most 1.5x the control and
   4 KiB p99 at most 1.5x the control, per family.
Holdout confirms 1, 2 and reports 3-5. A failure of 1 or 2 on holdout reverts the default.

## Revision 1 (before any holdout lane; dev only)

Candidate v1 failed rule 4 on dev (optimize CPU yq 3.41x, grep 1.76x, TypeScript 1.62x archive): the
graph planner encodes every candidate envelope, so LZRC ran on every candidate. Candidate v2 (the
commit that adds this section): plans are priced and verified with DEFLATE frames exactly as before
(an upper bound); only the published envelope is recoded (`xdLZRCRecode`, each LZRC payload decoded
back before use). Rules 1-5 unchanged; dev is re-run on v2, then holdout.

## Revision 2 (before any holdout lane; dev only)

Dev v2 passed rules 1-4 (archive and mixed: -4.8% over families with deltas, CPU 1.03-1.25x). Rule 5 was
not informative: two signed runs flipped (TypeScript whole p50 1.71x then 0.85x; 4 KiB p99 1.40x then
2.43x; control grep p99 31 then 209 ms), and the read profile shows the current versions it reads are
pins in both lanes (no frame decode). The replay panel on the delta versions themselves measured the real
cost: LZRC adds ~25 ns per program byte (frame decode 37 vs 290 MB/s), +2.3 to +98 ms per whole replay.
Candidate v3 (this commit): parallel frame decode on replay, and a frame takes LZRC only when its saved
bytes pay for that decode at the optimizer profile's read rates (archive 0: every smaller frame; mixed
1 B/us whole, 20 B/us sparse; hot 10 and 400). Rule 5 becomes: the replay panel (whole replay of every
delta version, DEFLATE-frame vs LZRC-frame store, helpers free and exhausted) and TestDF29Signed are
reported per family; no fixed latency gate. Rules 1-4 unchanged and re-run on dev for v3.

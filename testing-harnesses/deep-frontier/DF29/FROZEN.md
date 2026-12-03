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

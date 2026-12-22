# F49 state

Status: complete (F49_COMPLETE)
Owner token: 5ce299fb95f725d924e93b472f3b5380
Lease: released 2026-12-22T16:40:50Z by the owner token; renewer stopped at 2026-12-22T16:40:13Z.
Branch: audit/f49-ordered-stream-storage, directory testing-harnesses/audits/F49 only. Branch base 71678f1da (audit base used by F31-F48).
Engine pin: research/next 7d140c33f3d0730ef793a643df4e27230477e9d1 (DF128-DF131 COMPLETE and integrated, engine blob ed6336f9). Partially
qualified as recorded by F48 (fast passed on a4ea67b8, same engine blob; authority exited 1 on two test-only failures, gate not rerun).
Latest closed published research/next at claim; DF132-DF135 were active and not used. No final DF gate, broad race or full qualify run.
Predecessor: F48_COMPLETE 2626992be, lease released 2026-12-22T14:42:07Z, author/committer insightlabs38-pixel; verified 2026-12-22T14:44Z.

## What exists
- patches/0001-0003: git am on 7d140c33 -> engine blob b04adc63 (checked: applies, builds, author/committer insightlabs38-pixel).
  Local branch f49-cand 78bd3e56 in a disposable worktree, not pushed. Held-out runs used the binary built from it
  (raw/ho/binaries.sha256). Dev sweep 2 used an earlier candidate (two fsyncs per append, no served manifest); dev 3-5 and the
  held-out runs share the final engine code (later edits were tests, comments and the generated source map/producer digest).
- FROZEN.md (written before held-out runs), README.md (verdict, tables, plan), IDEAS.md.
- code/: client (Go SigV4 load client), drv (run_arm.py driver, sweeps, score.py, compat.sh), lab (records.py declared schemas,
  layout_lab.py, mkqueries.py, score_h6.py), spec (stream and query specs; data paths point at scratch), engine/ (lab-only profiling
  hook and the amplification lab test, which needs a pieces/no-last knob not in the patch), renew.sh.
- raw/: dev (cost maps, amplification, dev selective reads), ho (held-out jsonl, score.txt, spread.txt), lab (dev/ho layouts,
  ho-h6-score.txt), tests (focused pin/cand, race), compat (pin reads candidate stores; old server overwrites on append), src.
- Data is not in the repo: numenta/NAB@ea702d75, logpai/loghub@dd61d095, elastic/examples@6d86454e (see README, FROZEN).

## Remaining obligations
None. Lease released 2026-12-22T16:40:50Z; results commit e99af9aa8; this is the F49_COMPLETE commit. Follow-up work is the R8 plan in README; ideas in IDEAS.md are not held work.

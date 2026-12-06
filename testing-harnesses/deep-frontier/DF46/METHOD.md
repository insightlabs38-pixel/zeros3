# DF46 method

1. Reconcile: DF45 closed DF45_EFFECTIVE at 04e574d7 (engine 788574f6). Read DF44 README/IDEAS/METHOD/REPRODUCE
   (D44-I2/I3/I7 hand-offs), the DF45 README/LEDGER, the zeros3.go cold path. DF45's plan cache covers planning
   kinds, not pack staging, so no shared artifact mechanism applies to cold coding.
2. Phase A (development, H44-units used as dev input, not a holdout): the F16 cost harness (DF44 copy plus a
   physical trace of every pack and record after maintenance, cold placement and each lifecycle round) on the
   incumbent. A/A, 7 runs; traces compared record by record (`code/cmptr.py`) to find the first differing
   decision. CPU profile of the cold step (`raw/phaseA`).
3. Lifecycle lane (new): ingest -> gc+repack -compress -> cold policy + rebalance -> two rounds of (delete every
   tenth key, history prune keeping 1 then 0 versions, gc, repack MaxLivePercent 95, gc) -> unchanged rebalance.
   Every stage reads every surviving object by SHA-256 and runs verify -deep (F16_VERIFY).
4. Development panel (`code/mkdev.py`, local inputs): Go `net` sources, three DF engine builds (binary history,
   26 MB each) and their sources (text history), random 6 MiB, synthetic 20,000 x ~768 B, plus H44-units.
   Arms: base (DF45 engine), m1 (candidate with cold carry off), cand. Rotated order (`code/abc.sh`).
5. Selection screen (`code/zeros3_df46lab_test.go.txt`): DF33 full trials vs depth-4/depth-2/early-stop trials;
   regret under full-trial pricing.
6. Freeze (FROZEN.md, committed) before fetching h46; 3 rotated reps per arm; `code/rules46.py`.
7. Qualification on the final identity: fast, root-qualify (strict), authority (both lanes + G1), targeted race,
   real-process SIGKILL (`TestDF46ColdCarryKill`), damage refusal, previous-binary read, static checks.
Timing hygiene: one 4-vCPU host; no other heavy job during A/B lanes; page cache not dropped. CPU is user+sys
from getrusage over the step.

# DF47 method

1. Reconcile: DF46 closed DF46_PARTIAL at 1c8e7a66 (engine d8929699). Read DF46 README/DESIGN/IDEAS/LEDGER, F21
   README/IDEAS (audit/df-f7-f14 b965e7f6; F21-I003 is this question), zeros3.go staging, carry, compressor paths.
2. Phase A (development; DF46's local dev panel + F16 lifecycle lane): physical trace of every pack and record
   after maintenance, cold placement and two lifecycle rounds; `code/survive.py` classifies each live record of a
   pass as untouched, moved byte-identical or recoded (`raw/phaseA`). Cold CPU profile of a lifecycle round.
3. Mechanisms built natively in zeros3.go (DESIGN.md); development arms on a new multi-epoch lane
   (`code/zeros3_df47life_test.go.txt`: 8% overwrite, 3% delete, 3% new near-copy keys per epoch, history keep 1,
   gc + repack 95 + gc, optional cold history + rebalance; exact oracle of every current and retained historical
   version, verify -deep, st_blocks per epoch, optional contract audit). Arms: base (DF46 binary), nocarry,
   noguard (DF46 keep semantics), cand (`code/arms.sh`, `raw/dev1`).
4. Freeze (FROZEN.md, committed 702c9fb8) before assembling h47 (`code/mkhold47.py`); 3 rotated reps
   (`code/arms47.sh`); evaluation `code/rules47.py`.
5. Qualification on the final identity: fast, root-qualify (strict), authority (both lanes + G1), targeted race,
   real-process SIGKILL (`TestDF47PlainCarryKill`), damage isolation, mutation check of the guard, DF46-binary
   read of a DF47 store, static checks.
Timing hygiene: one 4-vCPU host; no other heavy job during A/B lanes; CPU is user+sys from getrusage.

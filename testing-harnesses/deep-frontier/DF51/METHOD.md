# DF51 method

1. Reconcile (LEDGER): DF50 close 75e1846b DF50_PARTIAL; DF46-DF48 readmes over the DF45-48 handoff; DF46's
   unrestricted cold carry is not a baseline (DF47 live-cover repair). DF50's handoff pointed DF51 at the P
   split; the DF51 prompt sets the objective (context lifetime and cold CPU), which this batch follows.
2. Phase A attribution (dev inputs only, `code/mkdev51.py`, GOROOT src/net, Go tool binaries, synthetic logs
   and small text, zeros3.go source): pprof of the LZRC lab (`TestDF51LZRCLab`) and of a real first cold
   rebalance (`TestDF51ColdLab`); DF47's lifecycle harness for churn (keeps, refusals, carried records, CPU,
   st_blocks per epoch). Refusal attribution by temporary debug prints (uncovered bytes, candidate costs; the
   prints stay in the rejected patch only).
3. Lifetime branch: knob arms in the DF47 harness (dev2-dev5, 1-2 seeds, 4-8 epochs), decided on CPU, keeps and
   bytes; the branch was rejected before any holdout existed and is kept as a patch.
4. First-pass branch: byte equality of LZRC streams and of cold pack files against DF50 (dev6, hashes);
   staged-trial policy calibrated offline on per-block trial cost matrices (`TestDF51TrialMatrix`,
   `code/simstage.py`, `code/simproxy.py`; 111 dev batches of 16/64/256 records), then real selections
   (`TestDF51TrialRegret`, 51 batches) and the DF33 fixtures.
5. Frozen confirmation h51 (FROZEN.md, committed b82a9754 before generating h51): fresh local authentic families
   and labeled synthetic controls, base = DF50 engine, interleaved arms, medians, CPU = user+sys.
6. Qualification at the final source: fast, strict root-qualify, both authority lanes + G1 ledger, targeted
   race, static gates, DF50 <-> DF51 binary alternation on one cold store.
Timing host: 4 vCPU VM without hardware counters; single-run CPU varies 10-30%, so every decision uses
interleaved repetitions and medians, and byte equality where the claim is exactness.

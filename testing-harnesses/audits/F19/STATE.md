# F19 state

- Batch: F19 Write-Time Representation Architecture and Ingest-to-Optimize Economics
- State: **active** (claimed 2026-12-04T06:32Z)
- Run token: 9a0594a2b6d0ec83c5273e347580e577
- Lease-until: see the newest F19 commit body (45 min, renewed at checkpoints)
- Audit branch tip at claim: 0639bd8 (F18 close: COMPLETE)
- Predecessor: F18 closed COMPLETE at 0639bd8 (terminal close verified on remote)
- Primary source pin: 195bb29 (DF32 close, DF32_EFFECTIVE, closed 06:27Z today); tested engine 923d85a
  (DF32 "engine frozen for qualification"; zeros3.go and go.mod byte-identical between 923d85a and 195bb29)
- Secondary reference: 48f26a3 (DF31 close, F18's pin) for matched comparison with F18 receipts
- Development state at claim: research/next 195bb29 (DF32 closed; no DF33 claim seen)
- Main at claim: 2ac9caba60cc050a595cefef7b791aa718803c0e (unchanged)
- Dot: audit/dot 15d4bc6 (MA13 checkpoint), read only
- Launch context: launched alone by the owner's coordinator after F18 closed. Assignment: F19 only, no successor,
  no automation; owner away.

## Next step
Holdout frozen in HOLDOUT.md (this commit). Fetch it, build its trace, run the frozen lanes and rules.

## Progress
- 2026-12-04T06:32Z: claim.
- 06:40Z: engine 195bb29 built (go 1.27.0); dev corpus fetched, manifest identical to F18's dev manifest
  (2502 objects, 154,827,073 B).
- 06:50Z: chronological trace generator (code/make_trace.py: 8 epochs, versions spread over epochs, alias key,
  rollback, sliding history window, deletes, unrelated and identical overwrite controls) and the in-process lane
  harness (code/zeros3_f19_test.go, zeros3_f19_read_test.go) written; smoke run on mime-json/rnd/small passes.
  Smoke observation: arrival-time reverse deltas publish on every second arrival of mime-json; the mixed profile's
  read weight refuses the depth-2 chain the next step would create, so roots alternate.
- 06:54Z: dev whole-store lanes done (S0 54.74 MB, Sopt 40.49 MB, deferred optimize 48.0 CPU-s): ard keeps 48.0%
  of the benefit at arrival (38.6 CPU-s of write-time actions), fwd 55.0% (44.8), epoch 76.2% (103.1). After a full
  drain ard and epoch end at 43.88 MB (+8.4% vs Sopt) and the drain applies nothing more for epoch; all reads exact.
- 07:00Z: per-family dev cost map: same-key histories carry 97% of the optimize benefit (ts-js 6.89 MB, esb-elf
  6.80, mime-json 0.07, npmA 0.48 intra-package). The +8.4% is esb-elf alone (+58%): with keep-last-2 pruning,
  every incremental lane (ard, ardstar, epoch) strands a CDC root that the offline pass does not re-encode; without
  pruning (trace-dev-noprune) esb-elf ard keeps 60% at 0.29x CPU and every drain ends 3.9% below Sopt.
  Unrelated overwrites cost ard 4.2 CPU-s for nothing; a bottom-k MinHash at PUT scores them 0 vs >= 0.117 for
  every real version pair, so gate 0.05 is frozen for the holdout.

## Decisions made while the owner was away
- Holdout candidates chosen on dev: gated arrival reverse delta (cheap capture) and gated re-root (near-full
  capture); epoch (DF27 analog) as the eager control; fwd dropped (it delta-codes the current version and gains
  little over ard).
- Write-time lanes run in process (PutObject, DeleteObject, history prune, AuthorityOptimize with the research
  discovery hook) at GOGC=25 without a soft memory limit; drains run as separate CLI processes (the CLI's own
  memory policy). Disclosed in METHOD.md.
- Write-time actions are measured synchronously after the PUT returns, so PUT latency is unchanged by them; their
  latency is reported separately (what an inline design would add to the acknowledgement).
- Primary baseline 195bb29 (DF32 close), the newest closed development batch; it closed four minutes before the
  F19 launch, so the prompt's "DF32 active" secondary-control instruction is satisfied by using DF32 itself.

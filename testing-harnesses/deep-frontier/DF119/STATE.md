# DF119 state

DF119_COMPLETE DF120_COMPLETE DF119_DF120_INTEGRATED (odd integrator; published to research/next, see
raw/qualification.txt).

- Owner token: released 2026-12-16T23:53:41Z (was df119-85f89e933910, recovery of df119-8b19aa26f77c).
- Baseline: research/next ad28b485ba392d39b0d001ebfde469ff54dc1ed3 (DF117_DF118_INTEGRATED), same as DF120 claim.
- Candidate: f7b216c10eb9fbde0cd4e589d419cf592ad143bf (research/df119). Commits after it change only this STATE. Engine unchanged since
  ada6e24d; f7b216c1 adds TestDF119RemoteProofFaults, the sampling/rolling-refresh model and receipts.
- Evidence: README; raw/lab-ab.jsonl, raw/lab-full.jsonl, raw/sampling-model.txt, raw/focused.txt. No full gates yet.
- Interfaces for DF120: backup/restore section only (captureStore(…, base), durableBatch, copyFileBatched,
  artifactHead, checkImageObjects, verifyArtifactRemote, restoreCopy, lockRestore, backupBase). No change to
  repair, reachability, sync or remote object formats; no persistent format change. RemoteRestoreReport gains
  resumed/reused_*; RemoteBackupReport gains linked_*/base_mismatches; `backup create -base`.
- Integration plan: wait DF120_READY + released contributor lease; merge on research/df119-120-integration;
  regenerate Source map (DF106 tocshift.py against ad28b485) and rgProducerSource from combined source; interaction
  test TestDF119RepairRestoredLinkedArtifact (peer repair of each lost pack of a store restored locally from a
  linked artifact; exact roots; artifacts' bytes, link counts and remote verify unchanged); then validate.sh fast and
  authority (non-race) once each; publish DF119_COMPLETE DF120_COMPLETE DF119_DF120_INTEGRATED.
- Integration: research/df119-120-integration = DF119_READY 0fec33a6 + DF120_READY b004902c (lease
  df120-9035b30b4e01 released 23:27:11Z, baseline ad28b485); merge 7533ad76 (no conflict; Source map and
  rgProducerSource regenerated); interaction test be2d293e (TestDF119* and TestDF120* pass, also under RETIRE_ALL).
- Qualification on 67b3fa91: validate.sh fast PASS 162 s; validate.sh authority (non-race, one attempt) native lane
  125 selected 0 failing, authority lane 2624 selected 4 failing (DF120 test premises under retire-all, also on
  the DF120 candidate alone). Test-only fix f8321d06; TestDF120* rerun strict in authority and normal modes, 12/12 each.
- Remaining: none. No successor started.

# DF119 state

DF119_READY (odd integrator; partner DF120 peer repair / independent-domain protection).

- Owner token: df119-8b19aa26f77c (integrator lease kept). Lease expires 2026-12-16T22:48:55Z (UTC), renewed by STATE commits.
- Baseline: research/next ad28b485ba392d39b0d001ebfde469ff54dc1ed3 (DF117_DF118_INTEGRATED), same as DF120 claim.
- Candidate: ada6e24dafdd4f25a52d01b76db689cb6cda3726 (research/df119). Commits after it change only this STATE.
- Evidence: README; raw/lab-ab.jsonl (go dev, py held-out, rotated A/B incl. A/A slot), raw/lab-full.jsonl
  (240 MB), raw/focused.txt (normal + RETIRE_ALL focused). No full gates yet.
- Interfaces for DF120: backup/restore section only (captureStore(…, base), durableBatch, copyFileBatched,
  artifactHead, checkImageObjects, verifyArtifactRemote, restoreCopy, lockRestore, backupBase). No change to
  repair, reachability, sync or remote object formats; no persistent format change. RemoteRestoreReport gains
  resumed/reused_*; RemoteBackupReport gains linked_*/base_mismatches; `backup create -base`.
- Integration plan: wait DF120_READY + released contributor lease; merge on research/df119-120-integration;
  regenerate Source map (DF106 tocshift.py against ad28b485) and rgProducerSource from combined source; new
  interaction test: peer repair of a store restored from a (linked) artifact (protected closure), then gates
  validate.sh fast and authority (non-race) once each; publish DF119_COMPLETE DF120_COMPLETE DF119_DF120_INTEGRATED.
- Remaining: integration only.

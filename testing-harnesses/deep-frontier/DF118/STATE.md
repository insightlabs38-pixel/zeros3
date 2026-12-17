# DF118 state

DF117_COMPLETE DF118_COMPLETE DF117_DF118_INTEGRATED (even contributor; integrated and published by DF117, see
DF117/STATE.md and DF117/raw/qualification.txt).

- Owner token: released (was df118-49cab96d2d72).
- Baseline: research/next 36c8ab2585206a0de010aad79f6c867dce2be12e (DF115_DF116_INTEGRATED), same as DF117 claim 338e7611.
- Candidate: 2ee8dba9bc1f0377c24a8dd8fe19f7bb894abc74 (research/df118). Commits after it change only this STATE.
- Lease: released at DF118_READY.
- Evidence: README (retirement-grace defect, cost rule, bundle hold, held-out history A/B, safety analysis);
  raw/lab-hold.jsonl, raw/lab-hist.jsonl (counted; prices applied by code/sum.py, modeled), raw/focused.txt
  (native focused remote lanes), raw/focused-authority.txt (ZEROS3_G1_RETIRE_ALL=1 focused). No full gates.
- Interfaces for DF117:
  - maintSelectPacks: remoteCleanSelect(st, usages, rep) runs before the usage loop; for remote members under
    configured prices it replaces the MaxLivePercent test and disables the DF72 raw probe. Without REMOTE.json
    "cleaning" the map is nil and the incumbent rule is untouched, so DF117 threshold work on local packs
    composes; remoteCompactions returns nil under prices.
  - offloadCandidates now returns (due bool, wake time.Time); maintRemote calls maintWakeAt for held packs.
  - New: remoteBundleHold (24h), holdSmallGroups, RemoteOffloadReport.HeldPacks/HeldBytes,
    MaintReport.RemoteCleanObjects (remote_clean_objects), remoteConfig.Cleaning (remote init -cleaning).
    No persistent format change; REMOTE.json gains an optional field old readers ignore.
  - remoteRetireStub and remoteCollect stamp retirement mtimes (collect grace semantics).
- Integration gaps: regenerate rgProducerSource (ZEROS3_PRODUCER_UPDATE=1 TestDF45ProducerIdentity) and the
  Source map (DF106 tocshift.py against the integration base) from the combined source. Not run together:
  DF117 placement/observer changes with the online bundle hold (TestDF31*, TestDF37*, TestDF118OnlineBundleHold)
  and with the cost rule (TestDF118EconomicCleaner); the integration's fast/authority gates cover them.
  TestDF31RemoteCompaction pins remoteBundleHold=0 (its df31Converge expects same-pass offload).
- Remaining work: none. Future research: IDEAS.md.

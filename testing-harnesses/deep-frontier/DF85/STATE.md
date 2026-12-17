# DF85 state

- Owner token: released
- Role: DF85 contributor (physical pack lifecycle: segment rotation policy, pack selection, physical layout/repack cost). Partner and integrator: DF84 (research/df84; integration research/df84-85-integration).
- Baseline: research/next 0796cc9ed88035b0f0ab2eb330faddd6a65dd936 (DF82_COMPLETE DF83_COMPLETE DF82_DF83_INTEGRATED; same pin as DF84).
- Lease: released.
- Checkpoint: DF85_COMPLETE (candidate d82c563bb integrated with DF84 on research/df84-85-integration and published to research/next by the DF84 integrator; see DF84/raw/validation.txt).
- Integrator notes: zeros3.go changes maintRotateQuiet (two-call look, then a guarded rotate; segMgr.rotate unchanged), maintSelectPacks (hot-tier small-pack merge via maintMergeSmall, optional), maintainPass/maintainOnline (MaintReport.live handed to the rotation), rawSampler.savingOf (split from saving), MaintReport.RotateDue and SmallMerged, Store.rotGain, and new segPrice, segGain, maintWakeAt, maintNow, segRotateRentHours, segPackCost and smallMergeFanIn. No delta, index or liveSet change. Regenerate rgProducerSource on the combined source (only the whole-source digest moves; rgProducerSums unchanged) and the source map. New test file zeros3_df85_test.go (not env-gated; subprocess kill cuts via TestDF85HelperProcess). Lab harness is under DF85/code (df85lab tag), not in the root suite.
- Remaining: none for DF85 (future work in IDEAS.md).

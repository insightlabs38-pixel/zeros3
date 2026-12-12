# DF85 state

- Owner token: released
- Role: DF85 contributor (physical pack lifecycle: segment rotation policy, pack selection, physical layout/repack cost). Partner and integrator: DF84 (research/df84; integration research/df84-85-integration).
- Baseline: research/next 0796cc9ed88035b0f0ab2eb330faddd6a65dd936 (DF82_COMPLETE DF83_COMPLETE DF82_DF83_INTEGRATED; same pin as DF84).
- Lease: released (DF85_READY)
- Checkpoint: DF85_READY. Candidate d82c563bb859e0fa6e54a8577bded253ddaf9b55 on research/df85 (baseline 0796cc9ed). Locally qualified per README: zeros3_df85_test.go plus DF20/37/59/65/71/72/75/83 and FB05, native and ZEROS3_G1_RETIRE_ALL=1. Not integrated.
- Integrator notes: zeros3.go changes maintRotateQuiet (two-call look, then a guarded rotate; segMgr.rotate unchanged), maintSelectPacks (hot-tier small-pack merge via maintMergeSmall, optional), maintainPass/maintainOnline (MaintReport.live handed to the rotation), rawSampler.savingOf (split from saving), MaintReport.RotateDue and SmallMerged, Store.rotGain, and new segPrice, segGain, maintWakeAt, maintNow, segRotateRentHours, segPackCost and smallMergeFanIn. No delta, index or liveSet change. Regenerate rgProducerSource on the combined source (only the whole-source digest moves; rgProducerSums unchanged) and the source map. New test file zeros3_df85_test.go (not env-gated; subprocess kill cuts via TestDF85HelperProcess). Lab harness is under DF85/code (df85lab tag), not in the root suite.
- Open for the integrator: validate.sh fast, combined affected-subsystem regression (maintenance-driving test files: b4-b9, df0/4/19/20/21/26/27/31/37/38/39/41/48/49/54/72/79/82/83, fb03/05/06, gf4; DF85 adds merges wherever 8 or more small hot packs exist) and standard non-race authority.
- Remaining: none for DF85 (future work in IDEAS.md).

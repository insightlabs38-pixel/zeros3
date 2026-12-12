# DF80 state

- Owner token: 418bb84dead4f337b1c5306dec7e77e1
- Role: DF80 contributor (remote pack read, range scheduling, cache economics) + DF80/DF81 integrator (research/df80-81-integration) + recovery owner for this pair
- Baseline: research/next 22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1 (DF79_COMPLETE)
- Lease: active until 2026-12-12T08:30Z (UTC), integrator
- Checkpoint: DF80_READY candidate f0cf7552ab685f83ddbc25eeebcda0ffa6ef2522 on baseline 22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1. DF81_READY seen (515897daa665c1381ee3d33d9e34c371ec156684).
- Integrator notes for the merge: both sides regenerated rgProducerSource and moved Source map lines; after merging, regenerate both (ZEROS3_PRODUCER_UPDATE=1 TestDF45ProducerIdentity; toc_check). DF80 producer sums are unchanged, DF81's 'O'/'P' sums change.
- Remaining: integrate DF80 + DF81 on research/df80-81-integration, validate (fast, combined affected regression, authority non-race, once each on the frozen tree), publish to research/next.

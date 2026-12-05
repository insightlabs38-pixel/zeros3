# ZeroS3 Dot research state

- Status: MA35 complete. Run token 8fad208e01c4093ef9d2f28a retains the campaign lease below.
- Tested baseline: DF37 d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356. DF38 closed 7a97e801e273c9a56317590a25b14cfd5549bb70; the combined patch cleanly applies and passed three smoke tests there. DF38 is the next unmodified research baseline.
- Last completed: MA35 exact sparse (262/346 to 1.8/2.3 microseconds) and dense single-level (55–70% less CPU) pack accounting on two native fixtures. Both qualified as patches, not new defaults. Dense fallback non-inferiority not established. Negative variants and warm tagged control preserved.
- Previous: LR24 f1f75a7e local pack retention; MA34 ca0670ad predictor slot ownership.
- Next: LR25 investigate exact liveness/lookup intersection for persisted locator runs, emphasizing page/bucket locality, cold work bounds, normal on-disk verification and mixed old/new tiers.
- Heartbeat: 2026-12-05T00:33:29Z. Lease until: 2026-12-05T01:18:29Z.

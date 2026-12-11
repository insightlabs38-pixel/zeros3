# DF75 state

- Owner token: a3c2be1115850844270fd3590f23d7e6
- Role: odd owner — DF75 candidate + DF75/DF76 integration (research/df75-76-integration) + recovery coordinator
- Baseline: research/next 6a060cad098a2347326645d02fff33bf072a0d93 (DF73_COMPLETE DF74_COMPLETE DF73_DF74_INTEGRATED)
- Lease: active until 2026-12-11T16:00Z (UTC) (pair/integration lease; held until the integrated close)
- Checkpoint: candidate on the baseline: units are the default writer of new stores; acknowledged ⇒ frames in visibility.log; shared views consistent (watermark proof / bounded confirm); durable cut of failed segment fsyncs; seal-sync hazard fixed; scan memo; bounded groups; split-specific tests pinned. A/B, probe, footprint receipts in raw/.
- Remaining: measurements (writer A/B, live shared opens, group bound, open scans, footprint), finish candidate, focused tests + targeted race, README/IDEAS, DF75_READY; then integrate with DF76.

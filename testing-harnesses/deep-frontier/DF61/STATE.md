# DF61 state

- Owner token: 945a3cddc6c3666968c24c8b00ff63ae (took over 9f979097… after lease expired 16:02Z)
- Source: research/next d2351551 (DF60 close: DF60_COMPLETE); incumbent engine zeros3.go d24a489d…
- Lease-until: 2026-12-09T23:05:00Z
- Status: active
- Checkpoint: candidate 2 (zeros3.go 6458e9475702fe88…): format 2 segments named .sg2 so pre-feature builds (dfbbc8b9) skip them; candidate 1 let that build delete them (TestDF40PrefeatureBinaryManifests failed). fast PASS.
- Remaining: strict root-qualify; targeted race (segment/DF52/DF56/DF61); crash/durability lanes (p1c crash, DF52); static; README qualification; close.

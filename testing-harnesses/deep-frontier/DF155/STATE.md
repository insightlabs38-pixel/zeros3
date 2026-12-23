# DF155 state

- Status: ACTIVE. Integrator slot 4 of group DF152/DF153/DF154/DF155.
- Owner token: df155-0df51fdbe601. Lease until 2026-12-23T22:17:45Z.
- Baseline pin: research/next 3286e72a1c89402384bf8287989873c138621f45 (DF148_COMPLETE DF149_COMPLETE DF150_COMPLETE DF151_COMPLETE
  DF148_DF149_DF150_DF151_INTEGRATED, leases released), engine blob 41fabe8c60e7769a411d3dde0321347790e42840.
- Predecessor DF151: COMPLETE and published 3286e72a, lease released. No recovery needed.
- Own work: done and tested on engine blob cea829f9 (README.md, raw/). No format, feature or kind taken; new disposable file plan-cache/packs.
- Merged, each READY on this pin with its lease released: DF152 ab93a98f, DF153 41573efb, DF154 90514f95. Combined focused tests pass in both modes.
- Gate fast, first run on 43815a72 (engine 35e06606): exit 1, 2448 pass, 2 fail. A defect of DF153 (a proof set accepted a base that rotted between two
  proofs), fixed in the engine with a new test; and a fixture that expected a second raw sample after a restart, corrected.
- Gate fast on 1df01581 (engine 3a9ca639): exit 0, 2451 pass, 292 skip, 0 fail. Authority runs on that source from 19:17Z; then report and publish.

# DF155 state

- Status: ACTIVE. Integrator slot 4 of group DF152/DF153/DF154/DF155.
- Owner token: df155-0df51fdbe601. Lease until 2026-12-23T19:15:27Z.
- Baseline pin: research/next 3286e72a1c89402384bf8287989873c138621f45 (DF148_COMPLETE DF149_COMPLETE DF150_COMPLETE DF151_COMPLETE
  DF148_DF149_DF150_DF151_INTEGRATED, leases released), engine blob 41fabe8c60e7769a411d3dde0321347790e42840.
- Predecessor DF151: COMPLETE and published 3286e72a, lease released. No recovery needed.
- Own work: done and tested on engine blob cea829f9 (README.md, raw/). No format, feature or kind taken; new disposable file plan-cache/packs.
- Next: poll DF152, DF153, DF154 every five minutes until READY with released leases, on this pin; merge; source map, producer sums, docs; test costs;
  freeze; validate.sh fast, then authority, once each; publish.

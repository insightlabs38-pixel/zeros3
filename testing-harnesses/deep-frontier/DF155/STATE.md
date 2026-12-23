# DF155 state

- Status: DF152_COMPLETE DF153_COMPLETE DF154_COMPLETE DF155_COMPLETE DF152_DF153_DF154_DF155_INTEGRATED. Published to
  research/next by fast-forward.
- Owner token: df155-0df51fdbe601. Lease released at publication, 2026-12-23T19:42:38Z; renewal stopped.
- Baseline pin: research/next 3286e72a1c89402384bf8287989873c138621f45 (DF148_COMPLETE DF149_COMPLETE DF150_COMPLETE DF151_COMPLETE
  DF148_DF149_DF150_DF151_INTEGRATED, leases released), engine blob 41fabe8c60e7769a411d3dde0321347790e42840. No recovery was needed.
- Merged, each READY on that pin with its lease released: DF152 ab93a98f, DF153 41573efb, DF154 90514f95.
- Source: 6513d05ce2cd33158520f48171a109b7641b0f1b, engine blob 3a9ca639dd7df6047f59a6286b6a68e7cbfae909; later commits hold only this report.
- Gates: validate.sh fast failed once (2 tests; one a defect, fixed in the engine) and passed on the changed engine. validate.sh authority, once,
  **exit 1**: one test, whose premise was corrected (tests only); it passed in both strict lanes; authority as a whole was not run again (README.md, Gates).
- Taken by this group: envelope magic `ZH2`, store feature `hstack1`, disposable file `plan-cache/packs`; report fields `rent_paid`, `rent_gain_bytes`,
  `rent_due`, `sketch_bytes`, `shared_bytes`.
- For the next group: 305 of 3155 tests have no recorded cost, 9.7% against fast's limit of 10%.
- Nothing pending.

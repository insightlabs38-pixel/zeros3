# DF151 state

- Status: DF148_COMPLETE DF149_COMPLETE DF150_COMPLETE DF151_COMPLETE DF148_DF149_DF150_DF151_INTEGRATED. Published to
  research/next by fast-forward.
- Owner token: df151-26d199bda6ac. Lease released at publication, 2026-12-23T12:43:06Z; renewal stopped.
- Baseline pin: research/next 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de (DF144_COMPLETE DF145_COMPLETE DF146_COMPLETE DF147_COMPLETE
  DF144_DF145_DF146_DF147_INTEGRATED, lease released), engine blob de6605d6d733d87d1abbf3f839be305e9b36b86d. No recovery was needed.
- Merged, each READY on that pin with its lease released: DF148 d426e105, DF149 ae17ef13, DF150 6d504c20.
- Source: 905badd78567e02995fe4ff24f937b662b989077, engine blob 41fabe8c60e7769a411d3dde0321347790e42840; later commits hold only this report.
- Gates: validate.sh fast exit 0. validate.sh authority, once, **exit 1**: one unexpected skip of a test helper, no failed assertion. The helper was
  corrected (tests only) and it and its driver passed in the strict lanes; authority as a whole was not run again (README.md, Gates).
- Taken by this group: store features `volextents`, `volumelog`, `filetrees`; volume root version 2; magics `ZVN2`, `ZVR2`, `ZS3VLOG1`, `ZVLR`, `ZS3FTREE`,
  `ZFN1`, `ZS3BFTR1`; paths `/_zeros3/v1/volume/`, `/_zeros3/v1/export`; discovery fields `volume_api`, `export`; command `tree`.
- For the next group: 304 of 3124 tests have no recorded cost, 9.7% against fast's limit of 10%.
- Nothing pending.

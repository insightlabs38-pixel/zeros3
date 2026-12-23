# DF147 state

- Status: DF144_COMPLETE DF145_COMPLETE DF146_COMPLETE DF147_COMPLETE DF144_DF145_DF146_DF147_INTEGRATED. Published to
  research/next by fast-forward.
- Owner token: df147-01d94b76f581. Lease released at publication, 2026-12-23T07:41:19Z; renewal stopped.
- Baseline pin: research/next f668c49236441474132e17cf0bc7d65d3a42db9d (DF140_COMPLETE DF141_COMPLETE DF142_COMPLETE DF143_COMPLETE
  DF140_DF141_DF142_DF143_INTEGRATED, lease released), engine blob 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. No recovery was needed.
- Merged, each READY on that pin with its lease released: DF144 e7cd37f2, DF145 f7850d34, DF146 f2707307.
- Tested source: e520a42146a66e440420d784cef2f518f1668c4f, engine blob de6605d6d733d87d1abbf3f839be305e9b36b86d; later commits hold only this report.
- Gates: validate.sh fast exit 1 once (three older tests, see README.md), then exit 0; validate.sh authority exit 0, once.
- Taken by this group: store features `journalfold`, `manifestpages`; journal record type 13; magics `ZJR1`, `ZMF5`, `ZCN1`, `ZMI5`; headers
  `X-Zeros3-Append-After`, `X-Zeros3-Operation-Id`; discovery fields `append_window`, `operation_window_seconds`, `snapshot_create_id`.
- For the next group: 301 of 3078 tests have no recorded cost, 9.8% against fast's limit of 10%.
- Nothing pending.

# DF123 state

- Status: COMPLETE. research/next fast-forwarded with DF123_COMPLETE DF124_COMPLETE DF123_DF124_INTEGRATED.
- Owner token: df123-965912b7d4ef. Lease released at publication (no renewer running).
- Baseline: research/next fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94 (DF121_COMPLETE DF122_COMPLETE
  DF121_DF122_INTEGRATED). DF124 used the same pin.
- Qualified tree: 476742f7 (merge of DF123_READY 909e8ee8 and DF124_READY dbcaba76). Gates once each:
  validate.sh fast PASS; validate.sh authority FAIL on TestDF80Readahead (known load flake, base fails it
  equally), diagnosed, strict DF80 rerun acknowledged (raw/qualification.txt). Later commits are docs only.

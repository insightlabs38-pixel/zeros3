# DF135 state

- Status: DF132_COMPLETE DF133_COMPLETE DF134_COMPLETE DF135_COMPLETE DF132_DF133_DF134_DF135_INTEGRATED. Published to
  research/next by fast-forward.
- Owner token: df135-011a78f50c62. Lease released at publication, 2026-12-22T21:02:44Z; renewal stopped.
- Baseline pin: research/next 7d140c33f3d0730ef793a643df4e27230477e9d1 (DF128_COMPLETE DF129_COMPLETE DF130_COMPLETE DF131_COMPLETE
  DF128_DF129_DF130_DF131_INTEGRATED, all four leases released), engine blob ed6336f93d887c5e2a3fd119fdcc7c852a18bba4. No recovery needed.
- Checkpoint 1: static-column coder (section 4b3) in the engine: delta frames (envelope version 5, ZW4, feature xd5) and pack
  codec 10 (feature packstatic); tests zeros3_df135_test.go pass; older suites reviewed, fixtures corrected.
- Interfaces for DF132-DF134: feature names xd5 and packstatic, envelope version 5, magic ZW4, frame mode 64 and pack codec 10 are taken.
- Resolved: DF132 uses pack codecs 8 and 9 (packref1); DF135 moved to 10. DF133 has representation kind 20, source1, ZS3G.
- Freeze 1 (43509858a) ran on the first held-out set: store -5.4%, but ranges read 5-15% slower. The block layout and decoder were reworked
  (freeze 2); that set counts as development data. Freeze 2 (fed96267) confirmed on the second set.
- DF132, DF133 and DF134 (READY, leases released) merged; combined engine frozen, blob 09f279f0; focused groups and race checks pass.
- Gates: fast exit 1 (stale test map, then 4 test failures); authority exit 1 (4 failures). All corrected in tests only and checked in a targeted
  way, not repeated (README.md, raw/gate/). Tested source: f76be315b, engine as in the gates; the commit after it holds only this report.
- Nothing pending. Further work: IDEAS.md.

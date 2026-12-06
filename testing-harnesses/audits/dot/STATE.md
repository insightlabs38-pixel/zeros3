# ZeroS3 Dot research state

- LR64 ACTIVE. Owner token: db57440f0ec54eae9bf956e64388babc. Heartbeat: 2026-12-06T02:49:42Z Lease: 45 minutes.
- Adopt closed DF42_PARTIAL cc44a306319c09426a898e357ee615a8e99308fa (upstream engine 018bfc884d4f1ff95593cd5a1ccd11525e7623d23953f2e5300d5fefac629a88). Upstream and preferred audit patches through MA111 commute with fuzz zero; active source 543541a4f4b8bafa16c957352ffc78db0c80fbb74b003f6c0e0bb6f839daa380. Recheck native wire after rebase.
- Test normalized-coordinate matching with original raw basis and native bounded v3 residual frames. Full, cold-ish uncompiled, and DF42 compiled frame replay controls; no engine changes yet.
- Publish only audit/dot.
- DF42 rebase verifies 138 unchanged wire cells. Actual standard v3 five-pair matrix and DF42 compiled ranges passed; broader fresh holdout and bounded read-fanout ablation underway.

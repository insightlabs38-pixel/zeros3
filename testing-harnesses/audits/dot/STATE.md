# ZeroS3 Dot research state

- MA129 ACTIVE. Owner token: 2c4533bef45f49adabefd4b613f90014. Heartbeat: 2026-12-06T09:10:50Z. Lease: 45 minutes.
- Frozen upstream DF44 closed at f59a37a6a703ecfe893fb522540d822336de658b. Native source chain through MA128 SHA-256 25d308c262eef9d2114fb7ce84a6d441d0b5bab667d397fb0838e53a4c144c3f.
- Last completed MA128: 923b87cde8061db7e1384122737ff6000932e269, see MA128/REPRODUCE.md and selected patch.
- MA129: see MA129/ACTIVE.md, captured counters and paired controls. Repack gate reduces open/layout work, but broad CPU benefit is not shown. Qualification still in progress: existing root repack CLI with VCS stamping disabled, complete synthetic-offload verification, race, then report.
- Next after closing MA129: LR80; reuse the branch and preserve the selected MA source chain. Publish only audit/dot.

# MA1714 | Skip a reconstruction family before spending an unavailable budget

Independent patch for DF77/78 at 6f3505b4ce112793e6ea6245bd2485b0f8933416. Apply at repository root with patch --fuzz=0 -p1. The family cannot contribute a partial placement; calculate its total required probes first and leave the normal per-window codec and estimate alone.

[MA1713](../MA1713/) measured a rejected three-revision family (63 windows left; needs 64). It fell from 32 failed-to-contribute probe reads and 5.77 MB allocation to none. Both arms at exactly 64 returned identical rank and costs; this is a budget-edge improvement, not a general speedup.

Clean qualification: three focused checks (exact below/at/above threshold, full native B5 reconstruction relayout and byte-exact reopen, producer identity), two corresponding race checks, Linux amd64/arm64 builds, and byte-exact zero-fuzz patch reproduction. No format or policy default change.

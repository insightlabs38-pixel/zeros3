# MA3968: keep the single-page control in the verifier factorial
The deterministic 80 short high-entropy keys formed one valid
page, so a test-only multipage assertion excluded the small
control. Keep that case and require multiple pages only for
1,536-row archives. No engine, allocation, disk read, outcome or
other correctness gate changes. Preserve the failed ordinary log;
complete all four shapes in ordinary and race through the live
serial queue.

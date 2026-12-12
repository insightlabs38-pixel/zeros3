# MA1715 | Cache reconstruction extent geometry once per candidate

Test-only change on DF77/78 engine blob 4eda202b6796f965c3d532772ecff10648ae3a61. Keep the incumbent price, including its geometry assumptions. Fuse two digest-indexed views into one table with current/planned windows. Look up each locator outside the per-probe loop and reuse the temporary visited-window set.

Native B5 family, 64 observed range probes / 33 pieces. Nine alternating pairs, 24 repeats of the isolated estimator per observation: medians 1.42 to 0.77 ms, 287,616 to 163,776 allocated bytes and 336 to 72 allocation calls. Complete decisions matched for normal, missing and duplicate order entries. Exact object replay. This measures only estimation, not the cost of reading the probe windows or the full layout pass.

# MA1718 | Cache whole-record window geometry inside one estimate

Independent patch against DF77/78 6f3505b4ce112793e6ea6245bd2485b0f8933416. Apply with patch --fuzz=0 -p1. Uses a single candidate-local table of current and planned extents and one temporary visited-window set; no cross-request cache. Keeps the exact incumbent estimator, including its format-1 geometry assumptions. The format-aware correction is separate.

Same native B5 workload as MA1715: 64 existing probes and 33 pieces, nine alternating pairs of 24 isolated pricing calls. Clean qualification repeated a median 1.28 to 0.71 ms, 287,616 to 163,776 allocated bytes and 336 to 72 allocation calls. Copied incumbent oracle agrees on the full order, empty order, omitted and duplicate order entries. Full B5 relayout and reopen preserved bytes; three focused checks, two race checks, both Linux builds, and exact producer/zero-fuzz checks passed. Do not extrapolate the isolated reduction to full repack or serving.

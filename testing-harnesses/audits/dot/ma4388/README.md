# MA4388: scratch-map probe, not selected
An isolated fan-in graph fixture exercises the existing DF117 authority refold
observer. Five paired rounds of 75 root folds; fresh observer scopes; exact
ordered callbacks and outlier discard in both ordinary and race runs.
At 511 vertices, allocations fell from 5.849 MB to 78.3 KB and median process
CPU from 7.46 to 2.54 ms. At 2,047 vertices: 24.30 MB to 324 KB and 27.17 to
12.76 ms. Four vertices gave up stock's zero allocations. The 8,191-node
fallback neither wins nor reuses its map. No production integration because
both ends can regress and the proof is synthetic, not a tier lifecycle.

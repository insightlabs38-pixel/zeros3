# LR818 · Small absolute reclaim floor is promising only on hot traces

Against LR817’s all-live guard, the 8 KiB body-dead floor left uniform
traffic unchanged and saved at most 4.1% active copies on the six hot
cohorts. The 32 KiB floor left all three uniform cohorts unchanged,
but saved 33.6–40.0% copied bytes in all six hot cohorts. After three
idle passes, modeled final disk was 0.4–1.1% larger, and 47–131 tombs
remained versus zero for the narrow guard. Two rotating-hot cohorts
kept copying through the third idle pass, so a larger floor does not
guarantee quiet maintenance. Every live key and generation replayed.

This is a workload-specific secondary lead, not a default. Do not
trade in the independently tested idle fix. If pursuing the floor,
first use genuine replication or authority state changes to test an
expiry/time boundary, actual net ext4 space and retained tombs.

Reproduce on matching traces with `node lr818/model.js` and
`node lr817/model.js`. Cohort rows are in `raw/hosted-result.json`.

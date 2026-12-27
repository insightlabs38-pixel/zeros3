#!/bin/sh
# Fetch the public artifact into user-selected local storage, not into Git.
set -eu
dest=${1:?Specify local dataset directory}
mkdir -p "$dest"
ref=ae6835ec3eeb0baa1a01f14120b319b92e2dd2e0
for file in ground_truth.csv D3_metric_candidates.json D3_metric.csv;do
 curl -fsSL --max-time 60 --max-filesize 50000000 "https://raw.githubusercontent.com/AIOps-Lab-NKU/SlowSight/$ref/backEnd/data/$file" -o "$dest/$file"
done
(cd "$dest";sha256sum -c <<'SUMS'
dc8152d04cba3e2957e6f487e0ce45dc79680a1e851c6417f50c3f23a8a7be1d  D3_metric.csv
1a0b56f9c38f06247a455f281f86ecd95954a4b356a7a5332dd1f15bf7478d84  D3_metric_candidates.json
d79736f90604708eb27cbb00d5c6519cacda28a5feb20e6dc28957baacb70747  ground_truth.csv
SUMS
)

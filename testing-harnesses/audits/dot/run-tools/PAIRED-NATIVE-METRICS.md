# Recalculate matched native comparisons
Each timed trial must log an explicit pair index and mode. The helper
fails instead of silently dropping a mode, duplicate, or incomplete
pair. Different heap limits, physical shapes and race/ordinary lanes
belong in separate groups or invocations. A lower rollup is a within-
fixture direction, not a confidence interval or a guarantee.

```sh
python3 run-tools/paired-native-metrics.py ma3422/raw/focus.log \
  --marker 'MA3422 sample' --arm narrow --compare 1 --group shape \
  --normalizer scans --metric bytes --metric ns
python3 run-tools/paired-native-metrics.py ma3423/raw/focus.log \
  --marker 'MA3423 units' --compare 3 --normalizer opens --metric bytes
python3 run-tools/paired-native-metrics.py ma3426/raw/focus.log \
  --marker 'MA3426 price' --arm follow --baseline false --compare true \
  --group rows --normalizer opens --metric openAlloc --metric openNS
```

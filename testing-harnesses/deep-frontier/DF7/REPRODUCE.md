# DF7 reproduction

Use Python 3 and NumPy for the field profile. The sampler uses only the
Python standard library. It requires public HTTP Range support and
checks each returned extent and sample SHA. The manifests pin original
byte offsets and mark the public upstream LFS digest separately.
Optimizer shard metadata is parsed with inert allowlisted metadata
types. The tensor payload remains original little-endian FP32 in the
sample, with no Torch or DeepSpeed dependency.

```sh
df7=testing-harnesses/deep-frontier/DF7
python3 "$df7/sample.py" development /tmp/df7-dev --expected "$df7/development.json"
python3 "$df7/profile.py" /tmp/df7-dev "$df7/development.json"
ZEROS3_DF7_DEVELOPMENT=/tmp/df7-dev GOMAXPROCS=2 go test -v -count=1 \
  -run '^TestDF7(ExactCoarsePlanes|DevelopmentControls|DevelopmentNumericLanes)$' -timeout 10m .
```

Capture or verify the confirmation samples using the metadata pins.
Open the confirmation numeric results only under the frozen protocol.
The original OLMo and SmolLM weights are sampled at leading and middle
complete-row neighborhoods. The Stanford moments are contiguous
partition slices at four predetermined locations. No tensor beyond
the selected byte regions is reproduced by this experiment.

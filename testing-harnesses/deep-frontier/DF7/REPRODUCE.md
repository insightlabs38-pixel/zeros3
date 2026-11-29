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

Run the [frozen confirmation protocol](CONFIRMATION.md) for the two
independent lineages. The engine-level detached path retains the same
candidate programs and storage layout. Verify the materialized Stanford
choice separately after the publication refactor.

```sh
GOMAXPROCS=2 ZEROS3_DF7_CONFIRMATION=/tmp/df7-confirm-b go test -v -count=1 \
  -run '^TestDF7IndependentHistories$/^stanford-moments$/^n4$/^partial-oracle$' -timeout 5m .
```

Compile `zeros3.go` from commit `61720e6` for the old reader. Use
its executable path for the existing-format proofs. The importance
matrix regression exercises a real dependency in the quantized code.

```sh
GOMAXPROCS=2 ZEROS3_DF7_DEVELOPMENT=/tmp/df7-dev \
  ZEROS3_DF7_OLD_READER=/tmp/zeros3-before-df7 go test -race -v -count=1 \
  -run '^(TestDF7(CompactNumericSlots|CompactedOldReader|CompactedNumericRetainsImportanceMatrix|DetachedNumericPublication|ExactCoarsePlanes)|TestAuthorityZN7(ModelHistory|BaseRetentionRevertAndFeature)|TestZN7EncoderStoresNonportableWindowsAsBytes)$' -timeout 6m .
go build -o /tmp/zeros3-after-df7 zeros3.go
```

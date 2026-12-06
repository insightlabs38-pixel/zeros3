# MA156 reproducibility

Use the LR93-selected source (3ce6d5e0…fcf85) as zeros3.go in a
temporary Go 1.27 module. Use raw/corpus-sha256.txt and LR92's
public corpus preparation notes to build the same `MA156_CORPUS`.
The main pass has six real/modified fixture batches; MA156_HOLDOUT=1
runs five fixed additional batches including the no-native-probe check.

Copy src/*_test.go and generate `instrument.go`:

```sh
python3 src/generate.py "$BASE" > instrument.go
{ printf 'package main\nimport "sync"\n'
  for m in framed capped; do python3 src/firstgen.py instrument.go "$m"; done
} > first_modes.go
GOMAXPROCS=2 go test -v -run '^TestMA156'
```

Replace rank_test.go with shortlist_test.go.fixture for the protected
ranker sweep. Set MA156_HOLDOUT=1 for its additional cohort. To test
the engine preview, apply protected-six-preview.patch (or use
previewgen.py and gofmt) in a separate scratch copy, retain instrument.go
generated from baseline, replace active test fixture with
preview_proof_test.go.fixture, and run TestMA156PreviewParity.
Do not add this patch to the selected chain. Raw times include
in-memory selection and no physical read allowance for pricing.

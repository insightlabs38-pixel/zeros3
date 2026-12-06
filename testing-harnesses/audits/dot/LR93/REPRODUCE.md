# LR93 reproducibility

Use Go 1.27 and the exact MA155 source (SHA-256 ed7ab304…ef779).
Use LR92 corridor inputs listed in raw/corpus-sha256.txt; corpus names
and split seed are frozen in src/trainer_test.go. `LR93_CORPUS` selects
the location of these .bin files. Within each input file, training and
evaluation draw from nonoverlapping first-60%/last-40% portions.
The two held logs come from different sources than development logs.

In a temporary Go module, copy baseline as zeros3.go and copy the
normal *_test.go files from src. Generate the study modes (adjust
relative src/ paths before entering the scratch directory):

```sh
{ printf 'package main\nimport ("sync";"encoding/binary")\n'
  for x in base compact middle sparse offset2 offset4 hashed2 hashed4; do
    python3 src/generate.py "$BASE" "$x" study
  done
} > modes.go
LR93_SPARSE=1 GOMAXPROCS=2 go test -v -run '^TestLR93(Exact|Train)$' -count=2
GOMAXPROCS=2 go test -v -run '^TestLR93CounterStress$'
```

Apply patches/selected.patch (or generate with qualgen.py and gofmt)
before TestLR93SelectedPerf and the native TestLR93Holdout. `LR93_NATIVE_ONLY=1`
runs only baseline and selected pack pairs. For extra suffix controls
use baseline engine, generate suffix_modes.go with suffixgen.py and
replace holdout_test.go with suffix_holdout_test.go.fixture (not both).
Raw repeats are split by line and numbered. Rebuild the table via
src/summarize.py using concatenated repeat.log plus stress, perf,
native and suffix receipts.

# MA155 screen

Use the verified MA154 cumulative source as `BASE` and the exact corpus
inputs from LR92. `MA155_CORPUS` names the directory of those .bin files.
See TESTING.md on batch closure for final qualification.

Copy BASE as zeros3.go and initialize a Go module (Go 1.27.0) in a scratch
directory, then copy trial_test.go there. Generate modes.go with:

```sh
{ printf 'package main\nimport ("sync";"crypto/sha256";"slices")\n'
  for mode in base scratch nil construct score combined; do
    python3 src/generate.py "$BASE" "$mode" study
  done
} > modes.go
GOMAXPROCS=2 ZEROS3_MAINT_WORKERS=2 go test -v -run '^TestMA155'
```

For native artifact proof use the screened engine (apply combined-screen.patch)
and rename the lab helper `newNativeDictWith` to `newNativeDictWith155Lab`
in modes.go and trial_test.go only. Copy artifact_test.go into the native
test directory; run TestMA155StageArtifact plus relevant DF33/DF23 tests.
Screen receipts are one unqualified rotation, not performance claims.

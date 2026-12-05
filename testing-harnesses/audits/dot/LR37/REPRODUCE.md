# LR37 reproduction
Copy this unit to a writable working directory. Go 1.27.0 linux/amd64 and Python 3 were used. A clone REPO must contain closed DF39 and MA56. Building the complete root tests may need several GiB of compiler cache. All PDFs remain outside Git; use SOURCES.md and raw/paper-fingerprints.tsv for provenance, not network state in the reproducible benchmark.

```sh
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base full raw tmp
git -C "$REPO" show "$pin:zeros3.go" >base/zeros3.go
git -C "$REPO" show "$pin:go.mod" >base/go.mod
export TMPDIR="$PWD/tmp" GOMAXPROCS=3
# The supplied captures are exact generated artifacts. Regenerate separately
# only if desired; cache keys depend on the executable build hash.
# bash code/capture.sh "$REPO" small
# bash code/capture.sh "$REPO" wide
cp code/{codec.go,experiment_test.go} tmp/
go test -c -o "$PWD/tmp/codec.test" "$PWD/tmp/codec.go" "$PWD/tmp/experiment_test.go"
bash code/experiment.sh train
bash code/experiment.sh holdout
bash code/experiment.sh controls
(cd code; go test -v -count=1 -run '^TestLR37OrderControl$' codec.go experiment_test.go locality_test.go)
python3 code/diagnose.py
# Native harness needs the root test files from DF39. Capture also prepares these.
git -C "$REPO" archive "$pin" go.mod $(git -C "$REPO" ls-tree --name-only "$pin"|grep '_test.go$')|tar -xf - -C full
bash code/native.sh "$REPO" stock prealloc scale
bash code/load.sh
bash code/qualify.sh
```
For CPU-affinity availability, adapt the requested CPU IDs in both benchmark scripts without changing or mixing CPUs within a pair. Tests/benchmarks operate on generated stores or fixture copies only. The stock fixture reads and writing stronger codec files check actual frame/key/CRC and retained row/plan behavior. The extracted native same-format patch is independent of the optional experimental compression patch. Never apply experiments directly to a live authority store. There is no authoritative format migration.

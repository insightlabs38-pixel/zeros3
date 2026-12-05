# MA58 reproduction
Go 1.27.0, Python 3, Git and Linux CPU affinity. Use a checked clone REPO and a writable copy of this audit directory. FIXTURE is the generated LR37 text-wide history before optimizing; prepare that fixture once using the LR37 instructions. The rank and exactness tests also create their own deterministic fixtures.

```sh
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base full raw tmp
git -C "$REPO" show "$pin:zeros3.go" >base/zeros3.go
git -C "$REPO" show "$pin:go.mod" >base/go.mod
export TMPDIR="$PWD/tmp" GOMAXPROCS=3
bash code/native.sh "$REPO" stock all
bash code/bench.sh "$FIXTURE"
python3 code/pairs.py bench
bash code/independent.sh "$REPO" "$FIXTURE"
bash code/native.sh "$REPO" selected
bash code/recheck.sh "$FIXTURE"
bash code/aliases.sh "$REPO"
bash code/qualify.sh "$REPO"
```
Adapt CPU numbers 2 and 5 to the host and document affinity substitutions. Independent runs resume missing compiled/exact variants; do not compare averages from a different machine or source pin. Complete builder timings cover the actual rgBuild path, not the full generation/encoder/optimization pass. The alias-heavy profile is a constructed native cohort with authentic manifests and a very small number of unique bodies; report it separately. Apply any patch only to its pinned or explicitly verified source.

Run bash code/writer.sh after the measured cohorts to reproduce the separate io.Writer diagnosis and full one-file build. Stock is expected to fail the nonempty count controls while keeping emitted bytes and piece ends exact.

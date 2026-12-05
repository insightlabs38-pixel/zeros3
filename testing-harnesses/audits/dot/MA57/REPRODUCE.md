# MA57 reproduction
Use Go 1.27.0 on Linux and a repository clone REPO containing the DF39 pin and earlier audit patches. Work in a writable scratch copy of this audit directory. The whole optimizer benchmark reuses the LR37 generated text-wide authority fixture before any optimization; prepare it using LR37's native stock reproduction, then set FIXTURE to its text-wide directory. Microbenchmarks do not need a corpus.

```sh
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base full raw tmp
git -C "$REPO" show "$pin:zeros3.go" >base/zeros3.go
git -C "$REPO" show "$pin:go.mod" >base/go.mod
export TMPDIR="$PWD/tmp" GOMAXPROCS=3
bash code/native.sh "$REPO" stock all
bash code/policy.sh "$REPO"
bash code/native.sh "$REPO" dirty shadow edges stack seenmap epoch probe whole
bash code/bench.sh "$FIXTURE"
bash code/layout.sh
bash code/stamps.sh "$REPO"
bash code/layout-native.sh "$REPO"
bash code/native.sh "$REPO" selected
bash code/recheck.sh "$FIXTURE"
bash code/profile.sh "$FIXTURE"
bash code/qualify.sh "$REPO" "$DF24_FIXTURE"
```
The first all.patch is the exact early experiment; it uses the already-initialized whole scratch assumption. The later guarded whole variant also handles a minimal manually initialized evaluator without reusable touch maps. Apply the archived patch directly if reproducing that first checkpoint rather than regenerating it from the strengthened generator. The selected patch, including the final scratch guard, is generated and verified against the stated pin. Composed applies previously qualified unrelated changes without making them prerequisites for the isolated patches.

Use two available CPU IDs for alternating matched trials, or record the changes needed on your host. The layout screen extracts the actual closed-source projection function and pack constants, then compares unchanged order/accounting with an ordered active subset in a separate executable. It is a model-caller microbenchmark, not a claim about storage savings or proof of an integrated bitmap optimization.

The optional DF24_FIXTURE comes from MA56 native preparation. It runs the standalone CLI with plan-only settings, compares all normalized objective states and decisions, and verifies the real warm-cache lookup count.

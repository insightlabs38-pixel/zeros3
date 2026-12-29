#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3637/out/qualification.exit;then exit 0;fi
d="$base/zs-lr51-3635";mkdir -p "$d";python studies/3635/reproduce_corpus.py studies/3635/selected.tsv "$d" >studies/3637/out/producer-bf16.txt;cmp studies/3635/selected.tsv "$d/manifest.tsv"
f="$base/zs-lr51-3637-f32";mkdir -p "$f";python studies/3635/reproduce_corpus.py studies/3637/f32.tsv "$f" >studies/3637/out/producer-f32.txt;cmp studies/3637/f32.tsv "$f/manifest.tsv"
python studies/3637/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3637 '^TestBacklogNativePlane(Shuffle|ModelWire)3637$' producer_guard235_test.go owner_helpers1467_test.go studies/3637/out

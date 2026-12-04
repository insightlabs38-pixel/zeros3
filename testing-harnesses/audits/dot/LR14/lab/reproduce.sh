#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1")
go=$(realpath "$2")
scratch=$(realpath -m "$3")
inputs=$(realpath "$4")
here=$(cd "$(dirname "$0")" && pwd)
pin=923d85ad260e35c603cdb0a66255267dc7682605
mkdir -p "$scratch"
cd "$scratch"
cp "$here"/* "$here/../FROZEN.md" "$here/../FOLLOWUP.md" .
export GOCACHE="$PWD/cache"
"$go" version|grep -q ' go1.27.0 '
git -C "$repo" show "$pin:zeros3.go" >base.go.txt
mkdir -p input
for family in go kube python;do
 python3 paths.py "$inputs/$family-1.tar.gz" "input/$family.paths"
done
sha256sum -c paths.sha256
bash run.sh "$go" build
bash run.sh "$go" screen
bash run.sh "$go" holdout
bash run.sh "$go" bench
bash run.sh "$go" race
bash posthoc.sh "$go"

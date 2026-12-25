#!/bin/bash
# Compose an isolated change over a named candidate without editing refs.
# Only the generated source map is replaced. Check the actual trial too.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
case "$1" in
 AH) rev=82cb097564a6f91542061508fa614a2835b8d0f1; patch=AH-interest; name=interest; map=-104,63;;
 AI) rev=87d7e2ad817131c98c979eddb7e35c546ece125f; patch=AI-project; name=project; map=-146,21;;
 *) exit 2;;
esac
bash "$D/code/verify-trial.sh" "$1" >&2
mkdir "$2"
root=$(realpath "$2")
export GIT_INDEX_FILE=$root/index
git read-tree "$rev"
gzip -cd "$D/patches/alternatives/$patch.patch.gz" > "$root/full.diff"
[[ $(grep -c "^@@ $map " "$root/full.diff") == 1 ]]
awk -v map="$map" '/^@@ /{skip=($2==map)} !skip{print}' "$root/full.diff" > "$root/body.diff"
git apply --cached --check "$root/body.diff"
git apply --cached "$root/body.diff"
git checkout-index --prefix="$root/" -- zeros3.go zeros3_astra_${name}_test.go
python3 testing-harnesses/z4/c1/srcmap.py "$root/zeros3.go"
git hash-object "$root/zeros3.go" "$root/zeros3_astra_${name}_test.go"

#!/bin/bash
set -euo pipefail
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
cd "$(dirname "$0")/.."
base="$PWD/ma3790/tmp"
mkdir -p "$base"
if [[ -s "$base/default.pack" && -s "$base/full.pack" && -s "$base/ids" && -s "$base/sources.sha256" && -s "$base/receipt.sha256" ]];then
 (cd "$base"; sha256sum -c receipt.sha256)
 exit 0
fi
scratch="$(mktemp -d "$base/pack-lab.XXXXXX")"
trap 'rm -rf -- "$scratch"' EXIT
git init -q --object-format=sha1 "$scratch"
mkdir "$scratch/without-hooks"
git -C "$scratch" config core.hooksPath "$scratch/without-hooks"
git -C "$scratch" config user.name "Fixture generator"
git -C "$scratch" config user.email "fixture@example.invalid"
git -C "$scratch" config core.autocrlf false
git -C "$scratch" config commit.gpgsign false
roots=(ma3382 ma3662 ma3782)
hashes=(379e2843c58b26c3a97af3799f458a923bb302ab eef6ce19277b07e3c3f2ecfdd416d5a4ce0cad5d e2c932bf3eee8a0f2dc6aff50bfde26d0fc24d47)
for i in 0 1 2;do
 owner="${roots[i]}/upstream"
 test "$(git hash-object "$owner/zeros3.go")" = "${hashes[i]}"
 cp "$owner"/{zeros3.go,go.mod,zeros3_b9_test.go,zeros3_rep_test.go} "$scratch/"
 git -C "$scratch" add zeros3.go go.mod zeros3_b9_test.go zeros3_rep_test.go
 d="2001-01-0$((i+1))T00:00:00Z"
 GIT_AUTHOR_DATE="$d" GIT_COMMITTER_DATE="$d" git -C "$scratch" commit -q -m "fixture-owner-${roots[i]}"
done
sha256sum "${roots[0]}/upstream/zeros3.go" "${roots[1]}/upstream/zeros3.go" "${roots[2]}/upstream/zeros3.go" >"$base/sources.sha256"
git -C "$scratch" rev-list --objects --no-object-names HEAD |sort -u >"$base/ids.tmp"
printf 'HEAD\n'|git -C "$scratch" pack-objects --revs --stdout --window=24 --depth=16 --threads=1 >"$base/default.pack.tmp"
printf 'HEAD\n'|git -C "$scratch" pack-objects --revs --stdout --window=0 --depth=16 --threads=1 >"$base/full.pack.tmp"
for f in default.pack full.pack ids;do mv "$base/$f.tmp" "$base/$f";done
(cd "$base"; sha256sum default.pack full.pack ids sources.sha256 >receipt.sha256)

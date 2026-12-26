#!/bin/bash
# Immutable source snapshots. Include each revision's own tests. The two
# single-test drivers differ only by name from the matching lab files.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12
case "$1" in
 pin) base=f668c49236441474132e17cf0bc7d65d3a42db9d; engine=3d05fc612d4e227357a8d0bd4158ee6c2b34d80a;;
 BJ) engine=0c1d2af883ba5c88889ae318c8a3813b208d2cfb;;
 BN) engine=83d21a43f6489bb59c3c92ceabe629a5ef5ac7a0;;
 *) exit 2;;
esac
out=$(realpath "$2")
root=$PWD
dir=$(mktemp -d "${TMPDIR:?}/anchor.XXXXXX")
git merge-base --is-ancestor "$base" HEAD
(
 export GIT_INDEX_FILE=$dir/index
 git read-tree "$base"
 if [[ $1 == BN ]];then
  gzip -dc "$D/patches/alternatives/BN-cooperate.patch.gz" > "$dir/change"
  grep -Fx "From: insightlabs38-pixel <insightlabs38@gmail.com>" "$dir/change" >&2
  git apply --cached --check "$dir/change"
  git apply --cached "$dir/change"
  [[ $(git rev-parse :zeros3_astra_cooperate_test.go) == $(sed -n '2p' "$D/raw/bn-source.txt") ]]
 fi
 [[ $(git rev-parse :zeros3.go) == "$engine" ]]
 git ls-files -z -- ':(top,glob)*.go' go.mod |git checkout-index -z --prefix="$dir/" --stdin
)
[[ $(git hash-object "$D/code/pace.go.txt") == db9800baa0039a4a90c4c353b6255c42e1362849 ]]
[[ $(git hash-object "$D/code/packed.go.txt") == a78ce3c3cda410054af7d2a87019924c9fa5814a ]]
cp "$D/code/pace.go.txt" "$dir/zeros3_astra_lab_test.go"
sed 's/^func TestAstraLab(/func TestAstraLayout(/' "$D/code/packed.go.txt" > "$dir/zeros3_astra_layout_test.go"
git hash-object "$dir"/zeros3{,_astra_lab_test,_astra_layout_test}.go
ln -s "$root/testdata" "$dir/testdata"
ln -s "$root/testing-harnesses" "$dir/testing-harnesses"
cd "$dir"
go test -vet=off -c -o "$out" .
"$out" -test.list '^TestAstra(Lab|Layout)$'

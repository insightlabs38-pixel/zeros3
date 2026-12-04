#!/usr/bin/env bash
set -euo pipefail
go=$1
flags=$2
mkdir -p patches alternatives patch-check
one(){
 local n=$1 spec=$2 target=$3
 python3 variants.py base.go.txt patch-check/variant.go "$spec"
 "$(dirname "$go")/gofmt" -w patch-check/variant.go
 diff -u --label a/zeros3.go --label b/zeros3.go base.go.txt patch-check/variant.go >"$target/$n.patch" || test $? = 1
 cp base.go.txt patch-check/zeros3.go
 (cd patch-check;git apply --check "../$target/$n.patch"; git apply "../$target/$n.patch"; cmp zeros3.go variant.go; git apply -R "../$target/$n.patch"; cmp zeros3.go ../base.go.txt)
}
one selected.stack "$flags" patches
case ",$flags," in
 *,digestwriter,*) one exact-fragment-digest digestwriter patches; one scatter-marshal-digest digest alternatives;;
 *,digest,*) one scatter-marshal-digest digest patches; one exact-fragment-digest digestwriter alternatives;;
esac
case ",$flags," in
 *,rightcap,*) one journal-reader-cap rightcap patches; one journal-rightsize right alternatives;;
 *,right,*) one journal-rightsize right patches; one journal-reader-cap rightcap alternatives;;
esac
if [[ ",$flags," == *,boundio,* ]];then one bounded-frame-read boundio patches;else one bounded-frame-read boundio alternatives;fi
if [[ ",$flags," == *,catalog,* ]];then one catalog-summary-stream catalog patches;else one catalog-summary-stream catalog alternatives;fi
one file-stat-only statio alternatives
one journal-read-ahead scanbuf alternatives
one journal-digest-reuse scanonce alternatives
sha256sum patches/*.patch alternatives/*.patch >patches.sha256

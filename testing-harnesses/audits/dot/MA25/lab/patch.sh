#!/usr/bin/env bash
set -euo pipefail
go=$1
mkdir -p patches alternatives patch-check
copy(){
 local tag=$1 flags=$2 folder=$3
 python3 variants.py base.go.txt patch-check/model.go "$flags"
 "$(dirname "$go")/gofmt" -w patch-check/model.go
 diff -u --label a/zeros3.go --label b/zeros3.go base.go.txt patch-check/model.go >"$folder/$tag.patch" || test $? = 1
 cp base.go.txt patch-check/zeros3.go
 (cd patch-check; git apply --check "../$folder/$tag.patch"; git apply "../$folder/$tag.patch"; cmp zeros3.go model.go; git apply -R "../$folder/$tag.patch"; cmp zeros3.go ../base.go.txt)
}
copy selected.stack hint,guardjoin,control,credit,length,snapshot patches
copy hint-mask hint patches
copy hint-mask-multiply hintmul alternatives
copy guard-merge guardjoin patches
copy control-reuse control patches
copy transfer-credit credit patches
copy wire-length length patches
copy snapshot-frame snapshot patches
copy sorted-merge sortjoin alternatives
copy snapshot-pregrow snapgrow alternatives
copy snapshot-crc-sink snapdirect alternatives
copy relay-arena arena alternatives
sha256sum patches/*.patch alternatives/*.patch >patches.sha256

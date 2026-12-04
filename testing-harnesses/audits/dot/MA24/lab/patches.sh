#!/usr/bin/env bash
set -euo pipefail
repo=$1
go=$2
flags=$3
pin=923d85ad260e35c603cdb0a66255267dc7682605
mkdir -p patches alternatives patch-check
git -C "$repo" show "$pin:zeros3.go" >patch-check/zeros3.go
copy_patch() {
  local tag=$1 args=$2 dest=$3
  # Diffs compare formatted source against the actual freshly read pin.
  python3 variants.py base.go.txt patch-check/variant.go "$args"
  "$(dirname "$go")/gofmt" -w patch-check/variant.go
  diff -u --label a/zeros3.go --label b/zeros3.go base.go.txt patch-check/variant.go > "$dest/$tag.patch" || test $? = 1
  cp base.go.txt patch-check/zeros3.go
  (cd patch-check; git apply --check "../$dest/$tag.patch"; git apply "../$dest/$tag.patch"; cmp zeros3.go variant.go; git apply -R "../$dest/$tag.patch"; cmp zeros3.go ../base.go.txt)
}
copy_patch selected.stack "$flags" patches
copy_patch compact-projection sparse patches
copy_patch projection-hash hash patches
copy_patch singleton-fold single patches
copy_patch ordered-fold orderedfold patches
copy_patch repair-annotation repair patches
copy_patch skip-dense skip alternatives
copy_patch dry-reuse dry alternatives
copy_patch dry-generation drygen alternatives
copy_patch cursor-prefix prefix alternatives
copy_patch definite-authority authority alternatives
sha256sum patches/*.patch alternatives/*.patch >patches.sha256

#!/usr/bin/env bash
# Run inside a scratch MA34 copy: DF37 zeros3.go, MA33 audit directory.
set -euo pipefail
src=$(realpath "$1");ma=$(realpath "$2")
export GOMAXPROCS=4
mkdir -p raw variants
for v in stock lut seed slot header link unitwire lut+slot+header slot+unitwire;do
  w="variants/$v";mkdir -p "$w"
  python3 code/variants.py "$src" "$v" "$w/zeros3.go"
  gofmt -w "$w/zeros3.go"
  cp "$ma/code/primitives_test.go" "$w/ma33_test.go"
  cp "$ma/code/native_test.go" "$w/ma33_native_test.go"
  cp code/ma34_test.go "$w/"
  (cd "$w"; go test -c -o a.test zeros3.go ma33_test.go ma33_native_test.go ma34_test.go)
  case "$v" in
    stock|slot|slot+unitwire)
      cp code/holdout_test.go code/footprint_test.go "$w/"
      (cd "$w"; go test -c -o confirm.test zeros3.go ma33_test.go ma33_native_test.go ma34_test.go holdout_test.go footprint_test.go);;
  esac
  case "$v" in
    stock|slot|header)
      cp code/header_owned_test.go code/window_alloc_test.go "$w/"
      (cd "$w"; go test -c -o diagnostic.test zeros3.go ma33_test.go header_owned_test.go window_alloc_test.go);;
  esac
done

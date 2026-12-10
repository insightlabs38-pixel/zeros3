#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
pin=3089901d308b78e293f0abfff2a24fd3626db12c
expected=ad9afa57e2e55ac025a9e11593dc69d628a9de5d
if [ -s ma879/pristine/zeros3.go ] && [ "$(git hash-object ma879/pristine/zeros3.go)" = "$expected" ];then exit 0;fi
file=ma879/tmp/df64.tar.gz
if [ ! -s "$file" ];then
 curl --proto '=https' -fsSL --retry 2 --connect-timeout 10 --max-time 100 "https://codeload.github.com/insightlabs38-pixel/zeros3/tar.gz/$pin" -o "$file.part"
 mv "$file.part" "$file"
fi
sha256sum "$file" >ma879/raw/archive.txt
tar -xzf "$file" --wildcards --strip-components=1 -C ma879/pristine "zeros3-$pin/go.mod" "zeros3-$pin/zeros3*.go"
test "$(git hash-object ma879/pristine/zeros3.go)" = "$expected"
printf 'pin=%s blob=%s\n' "$pin" "$expected" >ma879/raw/pin.txt
sha256sum ma879/pristine/zeros3.go >>ma879/raw/pin.txt

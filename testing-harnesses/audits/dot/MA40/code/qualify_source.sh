#!/bin/bash
# Produce the same qualified source in a scratch Go checkout from the measured baseline.
set -euo pipefail
unit=$(cd "$(dirname "$0")/.." && pwd)
out=$(realpath "${1:?candidate checkout}")
(
 cd "$out"
 echo '0baac9c6d1665ca1a690fb91d1b38388056b1d02fa3b53912c107e1f93a2b3e9  zeros3.go' | sha256sum -c
 patch -s -p1 --fuzz=0 <"$unit/patches/full-composition-from-df38.patch"
 echo '45ef8bd7683a6f5f2b7dbf7c012278df8b1620667f1d0cd0ce942896b24502fc  zeros3.go' | sha256sum -c
 cp "$unit/../LR28/code/"{parse_test.go,signed_test.go} .
 cp "$unit/code/"{ownership_test.go,tail_test.go,multiframe_test.go} .
)

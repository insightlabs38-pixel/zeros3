#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); scratch=$(realpath -m "$3")
here=$(cd "$(dirname "$0")" && pwd)
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
export GOMAXPROCS=4
mkdir -p "$scratch/input" "$scratch/raw"
root=$("$go" env GOROOT)
git -C "$repo" show "$pin:zeros3.go" > "$scratch/zeros3.go"
head -c 524288 "$scratch/zeros3.go" > "$scratch/input/engine-dev"
dd if="$root/pkg/tool/linux_amd64/compile" of="$scratch/input/compiler-elf" bs=65536 count=6 skip=16 status=none
head -c 393216 "$root/lib/time/zoneinfo.zip" > "$scratch/input/timezone-crosscheck"
git -C "$repo" show "$pin:testing-harnesses/z3/parquetz3/testdata/pa_none_plain.parquet" > "$scratch/input/parquet-plain"
(cd "$scratch/input"; sha256sum -c "$here/../INPUTS.sha256")
cp "$here"/lr7{,_followup}_test.go "$scratch/"
(
  cd "$scratch"
  "$go" version
  sha256sum zeros3.go lr7{,_followup}_test.go
  "$go" test -c -o lr7.test zeros3.go lr7{,_followup}_test.go
  ./lr7.test -test.v -test.timeout=4m -test.run '^TestLR7(Controls)?$'
) > "$scratch/raw/run.log" 2>&1
python3 "$here/summarize.py" "$scratch/raw/run.log"

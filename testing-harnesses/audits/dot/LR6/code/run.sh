#!/usr/bin/env bash
set -euo pipefail
repo=$1; go=$2; scratch=$3
here=$(cd "$(dirname "$0")" && pwd)
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
export GOMAXPROCS=4 LR6_CORPUS="$scratch/corpus"
mkdir -p "$LR6_CORPUS" "$scratch/raw"
root=$("$go" env GOROOT)
# Stage complete public inputs separately before taking stable byte ranges.
git -C "$repo" show "$pin:zeros3.go" > "$scratch/source"
head -c 393216 "$scratch/source" > "$LR6_CORPUS/zeros3-prefix"
dd if="$root/pkg/tool/linux_amd64/compile" of="$LR6_CORPUS/compiler-elf" bs=65536 count=6 skip=16 status=none
cp "$root/src/unicode/tables.go" "$LR6_CORPUS/unicode-tables"
head -c 393216 "$root/lib/time/zoneinfo.zip" > "$LR6_CORPUS/timezone-crosscheck"
git -C "$repo" show "$pin:testing-harnesses/z3/parquetz3/testdata/pa_none_plain.parquet" > "$LR6_CORPUS/parquet-plain"
(cd "$LR6_CORPUS"; sha256sum *) > "$scratch/raw/file-hashes.txt"
w="$scratch/engine"
git -C "$repo" worktree add --quiet --detach "$w" "$pin"
(
 cd "$w"; sha256sum zeros3.go; cp "$here/lr6_ranges_test.go" .
 "$go" test -c -o "$scratch/lr6.test" zeros3.go lr6_ranges_test.go
 sha256sum "$scratch/lr6.test" | cut -d' ' -f1
 "$scratch/lr6.test" -test.timeout=4m -test.v -test.run '^TestLR6NativeBudget$'
) > "$scratch/raw/qual.log" 2>&1
python3 "$here/summarize.py" "$scratch/raw/qual.log" > "$scratch/raw/metrics.tsv"

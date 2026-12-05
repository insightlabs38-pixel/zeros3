#!/usr/bin/env bash
# Run outside any active worktree; creates only the empty scratch directory.
set -euo pipefail
repo=$(realpath "${1:?ZeroS3 repository}")
work=$(realpath -m "${2:?empty absolute scratch directory}")
unit=$(cd "$(dirname "$0")/.." && pwd)
pin=7a97e801e273c9a56317590a25b14cfd5549bb70
mkdir -p "$work"
if [[ -n "$(ls -A "$work")" ]]; then echo 'Scratch directory must be empty' >&2; exit 2; fi
cd "$work"; mkdir {fixtures,tmp,raw,variants}
export MA39_FIXTURES="$work/fixtures" TMPDIR="$work/tmp" GOMAXPROCS=3
curl -fsSL --max-time 90 https://www.lua.org/ftp/lua-5.4.6.tar.gz -o fixtures/lua.tar.gz
curl -fsSL --max-time 90 https://nginx.org/download/nginx-1.27.3.tar.gz -o fixtures/nginx.tar.gz
printf '%s  %s\n' 7d5ea1b9cb6aa0b59ca3dde1c6adcb57ef83a1ba8e5432c0ecd06bf439b3ad88 fixtures/lua.tar.gz ba23a9568f442036b61cd0e29bd66a47b90634efa91e0b2cf2d719057a9b7903 fixtures/nginx.tar.gz | sha256sum -c -
gzip -dc fixtures/lua.tar.gz > fixtures/lua.tar
gzip -dc fixtures/nginx.tar.gz > fixtures/nginx.tar
zstd -q -f -T1 -3 --check fixtures/lua.tar -o fixtures/lua.tar.zst
zstd -q -f -T1 -7 --check fixtures/nginx.tar -o fixtures/nginx.tar.zst
sha256sum fixtures/* > raw/corpus.sha256
zstd --version > raw/zstd-version.txt
mapfile -t files < <(git -C "$repo" ls-tree --name-only "$pin" | grep -E '^zeros3.*\.go$')
for v in stock collect sync tree zcopy; do
  mkdir "variants/$v"
  git -C "$repo" archive "$pin" -- go.mod "${files[@]}" | tar -xf - -C "variants/$v"
  printf '%s  %s\n' 0baac9c6d1665ca1a690fb91d1b38388056b1d02fa3b53912c107e1f93a2b3e9 "variants/$v/zeros3.go" | sha256sum -c -
  cp "$unit/code/stream_test.go" "variants/$v/ma39_stream_test.go"
  if [[ "$v" != stock ]]; then (cd "variants/$v" && git apply --check "$unit/patches/$v.patch" && git apply "$unit/patches/$v.patch"); fi
  (cd "variants/$v" && go test -c -o "../../tmp/$v.test" .)
  "./tmp/$v.test" -test.v -test.timeout=8m -test.run '^TestMA39' > "raw/proof-$v.log"
  grep -oE 'MA39(GZIP|ZSTD).*' "raw/proof-$v.log" | sort > "raw/identity-$v.log"
  cmp raw/identity-stock.log "raw/identity-$v.log"
done
for v in collect sync tree zcopy; do
  filter='^BenchmarkMA39Gzip$'
  if [[ "$v" == zcopy ]]; then filter='^BenchmarkMA39(Zstd|Overlap)$'; fi
  for rep in 1 2 3 4 5; do
    if ((rep%2)); then order=(stock "$v"); else order=("$v" stock); fi
    for lane in "${order[@]}"; do
      "./tmp/$lane.test" -test.run '^$' -test.bench "$filter" -test.benchtime "${BENCHTIME:-100ms}" -test.count 1 -test.benchmem -test.cpu 3 > "raw/b-$v-$rep-$lane.log"
    done
  done
done

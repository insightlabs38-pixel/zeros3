#!/usr/bin/env bash
# Usage: bash run.sh ZEROS3_GIT_REPO EMPTY_SCRATCH
set -euo pipefail
repo=$(realpath "${1:?path to ZeroS3 git repo}")
root=$(realpath -m "${2:?path to empty scratch directory}")
unit=$(cd "$(dirname "$0")/.." && pwd)
pin=7a97e801e273c9a56317590a25b14cfd5549bb70
mkdir -p "$root"
[[ -z "$(ls -A "$root")" ]] || { echo "Use a new scratch directory" >&2; exit 2; }
cd "$root"; mkdir {fixtures,raw,variants,tmp}
export TMPDIR="$root/tmp" LR28_FIXTURES="$root/fixtures" GOMAXPROCS=3
zstd --version > raw/zstd-version.txt
grep -q 'v1\.5\.7' raw/zstd-version.txt || { echo 'Use Zstd CLI 1.5.7 for exact corpus generation' >&2; exit 2; }
fetch(){
 curl -fsSL --max-time 100 "$1" -o "fixtures/$2"
 printf '%s  %s\n' "$3" "fixtures/$2" | sha256sum -c -
}
fetch https://www.lua.org/ftp/lua-5.4.6.tar.gz lua.tar.gz 7d5ea1b9cb6aa0b59ca3dde1c6adcb57ef83a1ba8e5432c0ecd06bf439b3ad88
fetch https://www.lua.org/ftp/lua-5.4.7.tar.gz lua-next.tar.gz 9fbf5e28ef86c69858f6d3d34eccc32e911c1a28b4120ff3e84aaa70cfbf1e30
fetch https://nginx.org/download/nginx-1.27.3.tar.gz nginx.tar.gz ba23a9568f442036b61cd0e29bd66a47b90634efa91e0b2cf2d719057a9b7903
fetch https://github.com/meta/zstd/releases/download/v1.5.7/zstd-1.5.7.tar.gz zstd-source.gz eb33e51f49a15e023950cd7825ca74a4a2b43db8354825ac24fc1b7ee09e6fa3
for f in lua lua-next nginx;do gzip -dc "fixtures/$f.tar.gz" > "fixtures/$f.tar"; done
python3 - <<'PY'
from pathlib import Path
import gzip,random
p=Path('fixtures')
with gzip.open(p/'zstd-source.gz','rb') as f:(p/'zstd-src-fragment.tar').write_bytes(f.read(4<<20))
(p/'synthetic-unique.tar').write_bytes(random.Random(602005).randbytes(1<<20))
(p/'synthetic-repeat.tar').write_bytes(b''.join(b'blue-lime-gold-coral.'*57+str(i%19).encode() for i in range(1024)))
(p/'synthetic-raw-frame.tar').write_bytes(random.Random(196601).randbytes((p/'lua.tar').stat().st_size))
PY
for f in lua lua-next nginx zstd-src-fragment synthetic-unique synthetic-repeat synthetic-raw-frame; do
 case "$f" in lua|lua-next|synthetic-raw-frame) level=3;; nginx) level=7;; *) level=5;; esac
 zstd -q -f -T1 "-$level" --check "fixtures/$f.tar" -o "fixtures/$f.tar.zst"
done
sha256sum fixtures/* > raw/corpus.sha256
mapfile -t files < <(git -C "$repo" ls-tree --name-only "$pin" | grep -E '^zeros3.*\.go$')
for v in stock reader prefix both frame-stock frame frame-lazy fse-stock fse-skip fse; do
 mkdir "variants/$v"
 git -C "$repo" archive "$pin" -- go.mod "${files[@]}" | tar -xf - -C "variants/$v"
 printf '%s  %s\n' 0baac9c6d1665ca1a690fb91d1b38388056b1d02fa3b53912c107e1f93a2b3e9 "variants/$v/zeros3.go" | sha256sum -c -
 cp "$unit/code/parse_test.go" "variants/$v/lr28_parse_test.go"
 [[ "$v" != frame* ]] || cp "$unit/code/frame_test.go" "variants/$v/lr28_frame_test.go"
 [[ "$v" != fse* ]] || cp "$unit/code/fse_test.go" "variants/$v/lr28_fse_test.go"
 case "$v" in stock|frame-stock|fse-stock) ;; *) (cd "variants/$v" && git apply --check "$unit/patches/$v.patch" && git apply "$unit/patches/$v.patch");; esac
 (cd "variants/$v" && go test -c -o "../../tmp/$v.test" .)
 case "$v" in
  frame*) base=frame-stock; proof='^TestLR28FrameReset$';;
  fse*) base=fse-stock; proof='^(TestLR28ExactZstd|TestLR28FSE)$';;
  *) base=stock;proof='^TestLR28ExactZstd$';;
 esac
 "./tmp/$v.test" -test.run "$proof" -test.v -test.timeout=8m > "raw/proof-$v.log"
 grep -oE 'LR28(WIRE|FRAME).*' "raw/proof-$v.log" | sort > "raw/match-$v.log"
 cmp "raw/match-$base.log" "raw/match-$v.log"
done
for v in reader prefix both frame frame-lazy fse-skip fse; do
 case "$v" in
  frame*) base=frame-stock; family='^BenchmarkLR28Frame$';time=150ms;fixture='';;
  fse*) base=fse-stock; family='^BenchmarkLR28(FSE|Native)$';time=120ms;fixture=nginx;;
  *) base=stock;family='^BenchmarkLR28Native$';time=100ms;fixture='';;
 esac
 for i in 1 2 3 4 5;do
  if ((i%2)); then order=("$base" "$v");else order=("$v" "$base");fi
  for lane in "${order[@]}";do
   LR28_FAMILY="$fixture" "./tmp/$lane.test" -test.run '^$' -test.bench "$family" -test.count=1 -test.benchtime="$time" -test.benchmem -test.cpu=3 > "raw/b-$v-$i-$lane.log"
  done
 done
done

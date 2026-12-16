#!/bin/bash
# Restore only the exact synthetic files; do not repeat any HTTP or Go test.
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
want=0b2e999526c229dd6f7b268fbac60e11d9d175c20cf8055a8159bd1c458b16c7
verify512(){ printf '%s  %s\n' "$want" lr1080/fixtures/wide-512.vortex|sha256sum -c - >/dev/null 2>&1; }
valid_history(){ python3 ma4490/manifest.py lr1086/raw/files.jsonl lr1086/fixtures >/dev/null 2>&1; }
want_tail=b41555a3a48272e5dee0c3e6711e9aab0e31463dde1c4fc130f832550170ed87
verify_tail(){ printf '%s  %s\n' "$want_tail" lr1098/fixtures/tail.vortex|sha256sum -c - >/dev/null 2>&1; }
if [ "${1:-}" != --wheels-only ] && verify512 && valid_history && verify_tail;then printf '%s\n' 'Vortex/Parquet fixtures match pinned inputs; no reconstruction.';exit 0;fi
cache="${ZS_VX_RESTORE_CACHE:-/tmp/zs-vortex-restore}"
mkdir -p "$cache"/{wheels,vendor,stage}
manifest="$PWD/lr1080/raw"
if ! ( cd "$cache/wheels";sha256sum -c "$manifest/wheels.sha256" "$manifest/numpy.sha256" >/dev/null 2>&1 );then
 python3 -m pip download --no-deps --only-binary=:all: --dest "$cache/wheels" \
  vortex-data==0.97.0 pyarrow==26.0.1 numpy==2.3.5 protobuf==6.33.6 \
  substrait==0.28.0 substrait-extensions==0.79.0 substrait-protobuf==0.79.0 typing-extensions==4.16.0
fi
( cd "$cache/wheels";sha256sum -c "$manifest/wheels.sha256" "$manifest/numpy.sha256" )
while read -r _ wheel;do unzip -qo "$cache/wheels/$wheel" -d "$cache/vendor";done < <(cat "$manifest/wheels.sha256" "$manifest/numpy.sha256")
export PYTHONPATH="$cache/vendor" RAYON_NUM_THREADS=2 OPENBLAS_NUM_THREADS=1
if [ "${1:-}" = --wheels-only ];then exit 0;fi
if ! verify512;then
 env LR1080_MATERIALIZE_ONLY=1 python3 lr1080/probe.py "$cache/stage"
 echo "$want  $cache/stage/wide-512.vortex"|sha256sum -c -
 mkdir -p lr1080/fixtures
 cp --no-clobber "$cache/stage/wide-512.vortex" lr1080/fixtures/
 verify512
fi
if ! valid_history;then
 mkdir -p "$cache/stage/history" lr1086/fixtures
 python3 lr1086/materialize.py "$cache/stage/history" >"$cache/stage/history.jsonl"
 cmp "$cache/stage/history.jsonl" lr1086/raw/files.jsonl
 cp -n "$cache/stage/history/"*.{vortex,parquet} lr1086/fixtures/
 valid_history
fi
if ! verify_tail;then
 mkdir -p lr1098/fixtures
 env LR1098_MATERIALIZE_ONLY=1 python3 lr1098/run.py lr1086/fixtures "$cache/stage"
 echo "$want_tail  $cache/stage/tail.vortex"|sha256sum -c -
 cp -n "$cache/stage/tail.vortex" lr1098/fixtures/
 verify_tail
fi

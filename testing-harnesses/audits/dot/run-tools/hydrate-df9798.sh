#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p recovery-df9798
owner=ma3259/upstream/zeros3.go
test "$(git hash-object "$owner")" = aa73397937384e88f2646b2417ef8ce3327ffb0d
test "$(git hash-object ma3259/upstream/zeros3_df97_test.go)" = 320fd83c6783767e0995d0978a53ab3d070cca2c
test "$(git hash-object ma3259/upstream/zeros3_df98_test.go)" = baed5f2fdc72d2ad591aff8b40320a11d67965a0
test "$(git hash-object ma2510/tmp/srcmap.py)" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
test -x ma2567/tmp/official-updater
gofmt="$(dirname "$PWD")/toolchain/go/bin/gofmt"
for n in ma3262 ma3266 ma3268 ma3270 ma3275 ma3276 ma3277 ma3278 lr891 ma3279 ma3280 ma3281 lr894 ma3282 ma3283 ma3284 lr897 ma3285 ma3286 ma3287 ma3288 ma3289 ma3290 ma3291 ma3292 ma3293 lr898 ma3295 ma3296 ma3297 ma3298 ma3299 lr900 ma3300 ma3301 lr901 ma3302 ma3303 ma3305 ma3306 ma3307 ma3308 lr902; do
 mkdir -p "$n"/{src,raw,tmp}
done
# Reconstruct exact qualified engines from audited and hash-pinned forward patches.
for n in ma3266 ma3268; do
  dest="$n/src/zeros3.go"
  [[ ! -L "$dest" ]]
  cp "$owner" "$dest"
  patch --batch --fuzz=0 "$dest" < "$n"/sealed-*.patch >"recovery-df9798/$n-reapply.log"
  test "$(git hash-object "$dest")" = "$(cat "$n/raw/engine.blob")"
done
# Optional single-stamp artifacts can be reconstructed even when
# only their normal/producer phase receipts had been published.
for n in ma3276 ma3288 ma3292 ma3293 ma3298 ma3300 ma3301 ma3302;do
  if ! test -s "$n/raw/engine.blob";then continue;fi
  if ! compgen -G "$n/sealed-*.patch" >/dev/null;then continue;fi
  dest="$n/src/zeros3.go"
  test ! -L "$dest"
  cp "$owner" "$dest"
  patch --batch --fuzz=0 "$dest" < "$n"/sealed-*.patch >"recovery-df9798/$n-reapply.log"
  test "$(git hash-object "$dest")" = "$(cat "$n/raw/engine.blob")"
  if test -f "$n/run.exit"; then
    test "$(cat "$n/run.exit")" = 0
    expect=6
    if [[ "$n" == ma3298 ]];then expect=10;fi
    if [[ "$n" == ma3300 ]];then expect=7;fi
    if [[ "$n" == ma3301 ]];then expect=8;fi
    if [[ "$n" == ma3302 ]];then expect=7;fi
    if [[ "$n" == ma3288 || "$n" == ma3292 ]];then expect=14;fi
    for p in focus race; do test "$(grep -c '^--- PASS: Test' "$n/raw/$p.log")" = "$expect"; done
    for arch in amd64 arm64; do grep -q "build-$arch" "$n/raw/build-artifacts.txt"; done
  fi
done
python3 ma3263/test-source.py ma3259/upstream/zeros3_df98_test.go ma3266/src/zeros3_df98_test.go
python3 ma3266/build-tests.py ma3263/ma3263_test.go ma3266/src/audit_hedge_clean_test.go
"$gofmt" -w ma3266/src/audit_hedge_clean_test.go
python3 ma3270/generate.py "$owner" ma3270/src/zeros3.go
"$gofmt" -w ma3270/src/zeros3.go
# Restore only the original two fixture functions to the local test adapter.
python3 - <<'PY'
from pathlib import Path
s=Path('ma3240/ma3240_test.go').read_text()
a=s.index('func ma3240Fixture')
b=s.index('\nfunc ',a+1)
t=Path('ma3247/ma3247_test.go').read_text()
c=t.index('func ma3247Shape')
d=t.index('\nfunc ',c+1)
Path('ma3262/src/audit_reach_inputs_test.go').write_text('package main\nimport ("context";"crypto/sha256";"fmt";"testing")\n'+s[a:b]+'\n'+t[c:d]+'\n')
PY
"$gofmt" -w ma3262/src/audit_reach_inputs_test.go
if test -f ma3278/run.exit; then
  test "$(cat ma3278/run.exit)" = 0
  python3 ma3278/generate.py ma3268/src/zeros3.go ma3278/src/zeros3.go
  "$gofmt" -w ma3278/src/zeros3.go
  test "$(git hash-object ma3278/src/zeros3.go)" = "$(cat ma3278/raw/engine.blob)"
fi
if test -f ma3278/run.exit; then
  python3 run-tools/restore-detached-test-inputs.py ma3278/src
  "$gofmt" -w ma3278/src/audit_*test.go
fi
if test -f ma3285/run.exit; then
  test "$(cat ma3285/run.exit)" = 0
  cp ma3278/src/audit_reach_inputs_test.go ma3285/src/audit_reach_inputs_test.go
  cp ma3278/src/audit_capture_density_test.go recovery-df9798/ma3285-density.go.txt
  python3 ma3285/derive.py ma3278/src/zeros3.go ma3285/src/zeros3.go recovery-df9798/ma3285-density.go.txt
  "$gofmt" -w ma3285/src/zeros3.go
  test "$(git hash-object ma3285/src/zeros3.go)" = "$(cat ma3285/raw/engine.blob)"
fi
# The fetched blobs were separately checked against the remote checkpoint
# manifest. Restore completion markers only if their recorded gates agree.
for p in focus race; do
 grep -q 'PASS' "ma3259/raw/$p.log"
 test "$(grep -c '^--- PASS: TestDF9[78]' "ma3259/raw/$p.log")" = 12
 grep -q 'MA3266 exact grouped' "ma3266/raw/$p.log"
 grep -q 'MA3268 exact six observed roots' "ma3268/raw/$p.log"
 grep -q 'MA3270 exact failure retried' "ma3270/raw/$p.log"
 grep -q 'MA3272 exact orders=20' "ma3272/raw/$p.log"
 grep -q 'MA3273 exact current' "ma3273/raw/$p.log"
 test "$(grep -c 'MA3274 exact applied' "ma3274/raw/$p.log")" = 36
done
for s in ma3259 ma3266 ma3268; do
 for arch in amd64 arm64; do grep -q "build-$arch" "$s/raw/build-artifacts.txt"; done
done
test -s ma3272/raw/bench.log; test -s ma3273/raw/bench.log
for s in ma3259 ma3266 ma3268 ma3270 ma3272 ma3273 ma3274; do printf '0\n' >"$s/run.exit";done
printf 'Restored exact DF97/98 tree, qualified engines, required fixtures and seven remote receipt gates.\n'
if test -s ma3306/owner-root.json; then
    # Completion markers do not imply the computer retained the new root.
    # Restore by object identity before a later owner-specific stage needs it.
    if [[ ! -f ma3306/upstream/zeros3.go ||
          "$(git hash-object ma3306/upstream/zeros3.go)" != be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9 ]];then
        python3 ma3306/hydrate.py
    fi
fi

#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df121122/upstream"
test "$(git hash-object "$pin/zeros3.go")" = 3b2c46962e26fab7be202164469df936a8bc9c11
out="$root/ma4714";mkdir -p "$out/raw" "$out/profile"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1200000000 --age-hours .20 >&2
. ./run-tools/run_phase.sh
export MA4714_PROFILES="$out/profile"
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-ma4714.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
mkdir -p "$tmp/src" "$tmp/gotmp";export TMPDIR="$tmp/gotmp" GOTMPDIR="$tmp/gotmp"
for f in "$pin"/*;do
 case "${f##*/}" in zeros3.go) cp -- "$f" "$tmp/src/zeros3.go";; *) ln -s -- "$f" "$tmp/src/${f##*/}";; esac
done
cd "$tmp/src"
test "$(git hash-object zeros3.go)" = 3b2c46962e26fab7be202164469df936a8bc9c11
cp "$out/check.go" zeros3_ma4714_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3_ma4714_test.go "$root/owner-df121122/manifest.json");$GOMAXPROCS"
run_phase profile-focus "$out/raw/profile-focus.log" go test -count=1 -v -run '^TestMA4714FreshSignedProfile$' .
for f in cpu heap-before heap-after;do test -s "$out/profile/$f.pb.gz"; done
(cd "$out/profile"; sha256sum cpu.pb.gz heap-before.pb.gz heap-after.pb.gz >"$out/raw/profiles.sha256")
go tool pprof -top -nodecount=35 "$out/profile/cpu.pb.gz" >"$out/raw/cpu-top.txt"
go tool pprof -top -alloc_space -nodecount=35 -base "$out/profile/heap-before.pb.gz" "$out/profile/heap-after.pb.gz" >"$out/raw/alloc-top.txt"
printf '0\n' >"$out/run.exit"

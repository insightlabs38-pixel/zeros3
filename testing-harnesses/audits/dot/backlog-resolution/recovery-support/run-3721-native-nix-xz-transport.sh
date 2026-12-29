#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3721/out/qualification.exit;then exit 0;fi
for n in 3553 3558 3696;do test -f studies/$n/out/qualification.exit && test "$(cat studies/$n/out/qualification.exit)" = 0 || exit 0;done
w=$(mktemp -d "$TMPDIR/nix-xz3721.XXXXXX");trap 'rm -rf "$w"' EXIT
bash recovery-support/compose-3721-exact-xz.sh "$w"
blob=$(git hash-object "$w/transport/zeros3.go");printf '%s\n' "$blob" > studies/3721/out/composed-engine.txt
test "$blob" = d1c9d5b0b1090421fee2052fe6bf7685e1fe1af5
bash recovery-support/restore-nix-cache3550.sh
if ! test -d "$base/zs-nar3543/xz3559";then python studies/3559/producer.py "$base" >"$w/reproduced3559.json";cmp studies/3559/out/result.json "$w/reproduced3559.json";fi
python studies/3721/materialize.py "$w/transport/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/transport/zeros3.go" "$blob" studies/3721 '^TestBacklogNativeNixTransport3721$' producer_guard235_test.go owner_helpers1467_test.go studies/3721/out

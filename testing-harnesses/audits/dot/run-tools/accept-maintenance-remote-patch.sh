#!/bin/bash
# Validate named standalone DF123/124 candidates. Does not run tests.
set -euo pipefail
cd "$(dirname "$0")/.."
[[ $# == 1 ]]
stage="$1"
case "$stage" in
  ma4956)
    label=remote-decision-map
    race=6
    retire=2
    case "$(cat "$stage/raw/normal-lane.txt")" in
      legacy)
        normal=1; extra=focus-legacy,; normalbin=focus.test
        python3 "$stage/recover-focus.py" "$PWD/$stage"
        ;;
      full) normal=6; extra=; normalbin=owner-focus.test ;;
      *) exit 2;;
    esac
    ;;
  ma4962)
    label=maint-tier-path-reuse
    normal=7
    race=7
    retire=3
    extra=
    normalbin=owner-focus.test
    ;;
  ma4976)
    label=offload-unused-cohort-observer
    normal=5
    race=5
    retire=2
    extra=
    normalbin=owner-focus.test
    ;;
  ma4982)
    label=placement-destination-paths
    normal=6
    race=6
    retire=2
    extra=
    normalbin=owner-focus.test
    ;;
  ma4996)
    label=quiet-merge-ordinals
    normal=5
    race=5
    retire=2
    extra=
    normalbin=owner-focus.test
    ;;
  ma5000)
    label=remote-due-names
    normal=5
    race=5
    retire=2
    extra=
    normalbin=owner-focus.test
    ;;
  ma5002)
    label=protected-run-coalescing
    normal=5
    race=5
    retire=2
    extra=
    normalbin=owner-focus.test
    ;;
  ma5016)
    label=quiet-keep-singleton
    normal=5
    race=5
    retire=2
    extra=
    normalbin=owner-focus.test
    ;;
  ma5032)
    label=retire-ordinal-wide
    normal=5
    race=5
    retire=2
    extra=
    normalbin=owner-focus.test
    ;;
  ma5038)
    label=retire-ready-sort
    normal=5
    race=5
    retire=2
    extra=
    normalbin=owner-focus.test
    ;;
  ma5044)
    label=maintenance-verified-portfolio
    normal=10
    race=10
    retire=2
    extra=
    normalbin=owner-focus.test
    ;;
  *) exit 2;;
esac
grep -qx 0 "$stage/run.exit"
base="$PWD/owner-df123124/upstream/zeros3.go"
grep -qxF "$(git hash-object "$stage/src/zeros3.go")" "$stage/raw/engine.blob"
[[ "$(git hash-object "$base")" == 9ad1f5781e42094dc7573beacee8df0a469fac7a ]]
python3 run-tools/inspect-checked-phases.py --owner owner-df123124 --require-run-pin \
    --require "stamp,${extra}focus-binary,race-binary,owner-focus,owner-race,authority-focus,linux-amd64,linux-arm64" "$stage" \
    >"$stage/accepted-phases.json"
for lane in focus race; do
    b="$stage/tmp/owner-race.test"
    if [[ "$lane" == focus ]]; then b="$stage/tmp/$normalbin"; fi
    if [[ -f "$b" ]]; then
        sum="$(sha256sum "$b"|cut -d' ' -f1)"
    elif [[ -f "$b.gz" ]];then
        sum="$(gzip -dc "$b.gz"|sha256sum|cut -d' ' -f1)"
    else
        checked="$(<"$b.tmpfs-path")"
        [[ "$checked" == /tmp/zeros3-checked-test-output.*/"$(basename "$b")" && ! -L "$checked" ]]
        if [[ -f "$checked" ]]; then
            sum="$(sha256sum "$checked"|cut -d' ' -f1)"
        else
            [[ -f "$checked.gz" && ! -L "$checked.gz" ]]
            sum="$(gzip -dc "$checked.gz"|sha256sum|cut -d' ' -f1)"
        fi
    fi
    grep -qxF "$sum" "$stage/raw/$lane-binary.log.$lane-binary-artifact.sha256"
done
for spec in "owner-focus:$normal" "owner-race:$race" "authority-focus:$retire"; do
    log="$stage/raw/${spec%%:*}.log"
    [[ "$(grep -c '^--- PASS: Test' "$log")" == "${spec#*:}" ]]
    ! grep -qE '^--- (SKIP|FAIL): Test' "$log"
    grep -qx PASS "$log"
done
(
  cd "$stage/raw"
  for f in ../tmp/build-amd64 ../tmp/build-arm64 "../candidate-$label.patch" "../reverse-$label.patch";do
    want="$(awk -v f="$f" '$2==f {print $1}' build-patches.sha256)"
    [[ "$want" =~ ^[0-9a-f]{64}$ ]]
    if [[ ! -f "$f" && "$f" == ../tmp/build-* ]]; then
      got="$(gzip -dc "$f.gz"|sha256sum|cut -d' ' -f1)"
    else
      got="$(sha256sum "$f"|cut -d' ' -f1)"
    fi
    [[ "$got" == "$want" ]]
    printf '%s: OK\n' "$f"
  done
)
t="$(mktemp -d /tmp/zs-independent-maintenance-proof.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
patch -s --batch -o "$t/fwd.go" "$base" "$stage/candidate-$label.patch"
patch -s --batch -o "$t/rev.go" "$stage/src/zeros3.go" "$stage/reverse-$label.patch"
cmp "$t/fwd.go" "$stage/src/zeros3.go"
cmp "$t/rev.go" "$base"
printf 'Both Linux executable hashes and independent exact patch inverse checked; stage %s.\n' "$stage"

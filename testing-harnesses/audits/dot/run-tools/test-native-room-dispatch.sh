#!/bin/bash
set -euo pipefail
h="$(cd "$(dirname "$0")" && pwd)/native-build-room.sh"
sandbox="$(mktemp -d)"
trap 'rm -rf -- "$sandbox"' EXIT
cd "$sandbox"
for s in ma4760 ma4764 ma4768 ma4910 lr1196 lr1198;do
    mkdir -p "$s/tmp"
    printf '0\n' >"$s/run.exit"
done
touch ma4760/tmp/owner-focus.test.gz ma4764/tmp/owner-race.test ma4910/tmp/build-amd64 ma4910/accepted-phases.json lr1196/tmp/probe.test.gz lr1198/tmp/probe.test
ln -s "$sandbox/ma4764/tmp/owner-race.test" ma4768/tmp/owner-race.test
df(){ printf 'row\nx x x 300 x\n'; }
python3(){ printf '%s\n' "$*" >>calls; }
. "$h"; native_build_room 760
printf 'run-tools/pack-completed-test-binaries.py --lane race ma4764\nrun-tools/pack-completed-test-binaries.py --lane linux-amd64 ma4910\nrun-tools/pack-completed-test-binaries.py --lane probe lr1198\n' >expect
cmp calls expect

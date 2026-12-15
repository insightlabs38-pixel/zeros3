#!/bin/bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
ref='b44b80ff80ef578e28bf1b7e61e8daf9298b74f3'
d="$(mktemp -d /tmp/zeros3-expanded-recovery.XXXXXX)"
trap 'rm -rf -- "$d"' EXIT
cd "$d"
mkdir -p run-tools recovery-pack-audit
get() {
 local path="$1" blob="$2"
 curl -fsSL --retry 2 --connect-timeout 10 --max-time 40 "https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/$ref/testing-harnesses/audits/dot/$path" -o "$path"
 test "$(git hash-object "$path")" = "$blob"
}
get 'run-tools/recover-df9798.py' '71ad9935828b607220262701caa36be0227ec461'
get 'recovery-pack-audit/df9798-minimum.json' 'afdde25bc3afb15fbf7e71fe262e76683a61ebab'
get 'recovery-pack-audit/queue-inputs.json' '81b9fcce687e992e958b1cb6828eadbf747dfcd7'
{
 echo "MA3363 immutable checkpoint $ref"
 python3 run-tools/recover-df9798.py --overlay recovery-pack-audit/queue-inputs.json --overlay-ref "$ref" --df103-only
 python3 run-tools/recover-df9798.py --overlay recovery-pack-audit/queue-inputs.json --overlay-ref "$ref" --df103-only --check-only
 bash run-tools/resume-df103-current.sh --status | tee status
 grep -Fxq 'ma3357 complete' status
 grep -Fxq 'ma3358 pending' status
 grep -Fxq 'ma3359 pending' status
 grep -Fxq 'ma3360 pending' status
 grep -Fxq 'ma3362 pending' status
 test -f run-tools/bootstrap-df103-go.sh
 test "$(cat ma3331/run.exit)" = 0
 test -f ma3354/generate.py
 test ! -e ma3306/upstream
 test ! -e ma3335/upstream
 echo "MA3363 exact expanded recovery including compiler bootstrap, partial phase helper and cross-owner witnesses"
} >"$root/ma3363/raw/restore.log"
printf '0\n' >"$root/ma3363/run.exit"

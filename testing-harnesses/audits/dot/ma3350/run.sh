#!/bin/bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
ref='4202fc87505f0a9ec086bf8cc0ce68be3ab1a7b1'
d="$(mktemp -d /tmp/zeros3-df103-queue.XXXXXX)"
trap 'rm -rf -- "$d"' EXIT
cd "$d"
mkdir -p run-tools recovery-pack-audit
get() {
  local path="$1" blob="$2"
  curl -fsSL --retry 2 --connect-timeout 10 --max-time 40 "https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/$ref/testing-harnesses/audits/dot/$path" -o "$path"
  test "$(git hash-object "$path")" = "$blob"
}
get 'run-tools/recover-df9798.py' 'ae33a8d8cf209b52566b06478340d08a5499e284'
get 'recovery-pack-audit/df9798-minimum.json' 'afdde25bc3afb15fbf7e71fe262e76683a61ebab'
get 'recovery-pack-audit/queue-inputs.json' '2747332412d0b48eae87bd28c582eb846ed87a14'
{
 echo "MA3350 immutable checkpoint $ref"
 python3 run-tools/recover-df9798.py --overlay recovery-pack-audit/queue-inputs.json --overlay-ref "$ref" --df103-only
 python3 run-tools/recover-df9798.py --overlay recovery-pack-audit/queue-inputs.json --overlay-ref "$ref" --df103-only --check-only
 bash run-tools/resume-df103-current.sh --status | tee status
 for s in ma3337 ma3339 ma3340 ma3342 ma3343 ma3344;do grep -Fxq "$s complete" status;done
 for s in ma3345 lr910 ma3347 ma3348 ma3349;do
    grep -Fxq "$s pending" status
    test -f "$s/run.sh"
 done
 test -f lr910/generate.py
 test -f ma3349/fetch.sh
 test ! -e ma3306/upstream
 test ! -e ma3335/upstream
 echo "MA3350 exact expanded runtime and pending/completed classification, no native rerun"
} >"$root/ma3350/raw/restore.log"
printf '0\n' >"$root/ma3350/run.exit"

#!/bin/bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
d="$(mktemp -d /tmp/zeros3-phase.XXXXXX)"
trap 'rm -rf -- "$d"' EXIT
cd "$d"
. "$root/run-tools/run_phase.sh"
export AUDIT_INPUT_KEY='exact validated phase control'
mkdir -p first/ma1/raw resumed/ma1/raw corrupt/ma2/raw
(
 cd first
 run_phase focus ma1/raw/focus.log bash -ec 'printf "completed\n";echo ran >>calls'
 if run_phase race ma1/raw/race.log bash -ec 'printf "interrupted\n";exit 3';then exit 71;fi
 python3 "$root/run-tools/ready-phase-receipts.py" ma1 >ready
 test "$(wc -l <ready)" = 2
 grep -Fxq 'ma1/raw/focus.log' ready
 grep -Fxq 'ma1/raw/focus.log.focus.sha256' ready
 while read -r f;do cp "$f" "../resumed/$f"; done <ready
)
(
 cd resumed
 run_phase focus ma1/raw/focus.log bash -ec 'printf "completed\n";echo ran >>calls'
 test ! -e calls
 run_phase race ma1/raw/race.log bash -ec 'printf "recovered\n";echo ran >>calls'
 test "$(wc -l <calls)" = 1
 test "$(python3 "$root/run-tools/ready-phase-receipts.py" ma1 | wc -l)" = 4
 printf '0\n' >ma1/run.exit
 test -z "$(python3 "$root/run-tools/ready-phase-receipts.py" ma1)"
)
(
 cd corrupt
 cp ../resumed/ma1/raw/focus.log{,.focus.sha256} ma2/raw/
 printf 'changed\n' >>ma2/raw/focus.log
 test -z "$(python3 "$root/run-tools/ready-phase-receipts.py" ma2)"
)
echo 'MA3351 exact: reused verified focus, reran incomplete race, rejected modified receipt' >"$root/ma3351/raw/phase-resume.log"
printf '0\n' >"$root/ma3351/run.exit"

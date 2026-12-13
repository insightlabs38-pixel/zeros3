#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr751/run.exit ]||exit 0
. ./run-tools/run_phase.sh
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
(cd lr737/fixture;sha256sum -c ../raw/archives.sha256)
export AUDIT_INPUT_KEY="$(python3 -V);$(sha256sum lr751/preset.py lr735/raw/archives.sha256 lr737/raw/archives.sha256)"
run_phase curl-prior lr751/raw/curl-prior.log python3 lr751/preset.py curl-prior lr737/fixture/curl-8.21.0.tar.gz lr735/fixture/curl-8.23.0.tar.gz
run_phase curl-new lr751/raw/curl-new.log python3 lr751/preset.py curl-new lr735/fixture/curl-8.23.0.tar.gz lr735/fixture/curl-8.24.0.tar.gz
run_phase cmake-new lr751/raw/cmake-new.log python3 lr751/preset.py cmake-new lr735/fixture/cmake-4.3.5.tar.gz lr735/fixture/cmake-4.3.6.tar.gz
test "$(grep -h -c ' net=' lr751/raw/{curl-prior,curl-new,cmake-new}.log|xargs)" = "16 16 16"
printf '0\n' >lr751/run.exit

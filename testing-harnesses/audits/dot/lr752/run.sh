#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr752/run.exit ]||exit 0
. ./run-tools/run_phase.sh
base=lr752/tmp/cmake-4.2.3.tar.gz
sha=7efaccde8c5a6b2968bad6ce0fe60e19b6e10701a12fce948c2bf79bac8a11e9
if ! printf '%s  %s\n' "$sha" "$base"|sha256sum -c --status;then
 curl -fsSL --connect-timeout 15 --max-time 90 --retry 1 'https://github.com/Kitware/CMake/releases/download/v4.2.3/cmake-4.2.3.tar.gz' -o "$base.download" ||
 curl -fsSL --connect-timeout 15 --max-time 90 --retry 1 'https://cmake.org/files/v4.2/cmake-4.2.3.tar.gz' -o "$base.download"
 printf '%s  %s\n' "$sha" "$base.download"|sha256sum -c
 mv "$base.download" "$base"
fi
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
(cd lr737/fixture;sha256sum -c ../raw/archives.sha256)
python3 lr752/configure.py lr751/preset.py lr752/tmp/preset.py
export AUDIT_INPUT_KEY="$(python3 -V);$(sha256sum lr752/tmp/{preset.py,cmake-4.2.3.tar.gz} lr735/raw/archives.sha256 lr737/raw/archives.sha256)"
run_phase curl-prior lr752/raw/curl-prior.log python3 lr752/tmp/preset.py curl-prior-4k lr737/fixture/curl-8.21.0.tar.gz lr735/fixture/curl-8.23.0.tar.gz
run_phase curl-new lr752/raw/curl-new.log python3 lr752/tmp/preset.py curl-new-4k lr735/fixture/curl-8.23.0.tar.gz lr735/fixture/curl-8.24.0.tar.gz
run_phase cmake-wide lr752/raw/cmake-wide.log python3 lr752/tmp/preset.py cmake-wide-4k "$base" lr735/fixture/cmake-4.3.6.tar.gz
test "$(grep -h -c ' net=' lr752/raw/{curl-prior,curl-new,cmake-wide}.log|xargs)" = "16 16 16"
printf '0\n' >lr752/run.exit

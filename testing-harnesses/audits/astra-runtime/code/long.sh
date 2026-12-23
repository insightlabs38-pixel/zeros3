#!/bin/bash
# C and D built with the same observer. Supply GO's installed GOROOT.
set -euo pipefail
c=$1 d=$2
run() {
 echo "arm=$1 HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 PRIME_LONG=${PRIME_LONG:-0}"
 if [[ $1 == C ]]; then bin=$c; else bin=$d; fi
 "$bin" -test.run '^TestAstraLab$'
}
export OBSERVE_LONG=1
export CASES='bulk/0/1/64 medium/0/4/128'
for arm in C D D C; do run "$arm"; done
export PRIME_LONG=1
for arm in D C C D D C; do run "$arm"; done
# Independent real data. Use a newly selected Go tool under 16 MiB.
lab=$(mktemp -d "${TMPDIR:?}/long.XXXXXX")
mkdir -p "$lab/bin" "$lab/pkg/tool/linux_amd64"
ln -s "$(go env GOROOT)/bin/go" "$lab/bin/go"
ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$lab/pkg/tool/linux_amd64/compile"
export GOROOT=$lab HOLD=1 NOTRACE=1 CASES='exe/0/1/80 bulk/0/4/96'
for arm in C D D C C D; do run "$arm"; done

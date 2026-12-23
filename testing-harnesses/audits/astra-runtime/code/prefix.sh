#!/bin/bash
# Compare A (pin), B (FIFO), C (FIFO with a synchronous first run).
# The lab reads GOROOT/pkg/tool/linux_amd64/compile as data. Present an unseen executable in its place.
set -eu
lab=$(mktemp -d "${TMPDIR:?}/hold.XXXXXX")
mkdir -p "$lab/pkg/tool/linux_amd64"
mkdir "$lab/bin"
ln -s "$(go env GOROOT)/bin/go" "$lab/bin/go"
ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$lab/pkg/tool/linux_amd64/compile"
run() {
 echo "arm=$1 HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0"
 case "$1" in
 A) bin=$a ;;
 B) bin=$b ;;
 C) bin=$c ;;
 esac
 "$bin" -test.run '^TestAstraLab$'
}
a=$1 b=$2 c=$3
export CASES='exe/0/1/1 exe/0/1/72 bulk/0/1/96 exe/8192/4/80'
for arm in A B C C B A B A C; do run "$arm"; done
export GOROOT=$lab HOLD=1 CASES='exe/0/1/144 exe/4289/1/128 exe/4608/4/96 exe/4883/1/80+scrub'
for arm in C A B B C A A B C; do run "$arm"; done
export NOTRACE=1 CASES='exe/0/1/144'
for arm in A C C A; do run "$arm"; done

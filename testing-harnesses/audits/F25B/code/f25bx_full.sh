#!/bin/bash
# usage: full.sh <tree>...   full default-package suite with go1.27.5, one tree after another
. /home/user/env127.sh
for t in "$@"; do
  cd /home/user/$t || exit 1
  log=/home/user/w/runs/full_$t.log
  echo "# tree=$t commit=$(git rev-parse HEAD) zeros3.go=$(sha256sum zeros3.go|cut -d' ' -f1) $(go version) start=$(date -u +%FT%TZ)" > $log
  echo "# cmd: go test -count=1 -timeout 150m ." >> $log
  go test -count=1 -timeout 150m . >> $log 2>&1
  echo "# exit=$? end=$(date -u +%FT%TZ)" >> $log
done

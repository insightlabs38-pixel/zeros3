#!/bin/bash
W="$1";G="$2";P="$W/hwproof1031-study";D=/tmp/zs-hwproof1031-src;B="$W/fixture-tmp-1031/run.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1031_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$P/engine.txt"
(cd "$D";go test -c -o "$B" *.go)>"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";test "$r" = 0 || exit "$r"
for arm in default no-aes no-aes-sha;do case "$arm" in default) deb="" ;; no-aes) deb="cpu.aes=off,cpu.pclmulqdq=off,cpu.vpclmulqdq=off";; no-aes-sha) deb="cpu.aes=off,cpu.pclmulqdq=off,cpu.vpclmulqdq=off,cpu.sha=off";; esac
(cd "$D";TMPDIR="$W/fixture-tmp-1031" GOGC=90 GODEBUG="$deb" "$B" -test.run '^TestBacklogHWProof1031$' -test.v -test.timeout=20m)>"$P/$arm.txt" 2>&1;r=$?;echo "$r">"$P/$arm.exit";test "$r" = 0 || break;done
rm -f "$B";exit "$r"

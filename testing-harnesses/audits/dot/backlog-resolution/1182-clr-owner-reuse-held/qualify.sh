#!/bin/bash
set -u
W="$1";G="$2";Q="$W/clrowners1182-native";D="$W/fixture-tmp-1182/src";B="$W/fixture-tmp-1182/testbin"
export GOTMPDIR="$W/fixture-tmp-1182/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1182_ROOT="$W/clr112-corpus"
# Always qualify the preserved candidate rather than the temporary stock build.
cp "$Q/zeros3_backlog_owners1182_io_test.go" "$D/"
cp "$Q/zeros3_backlog_identity_test.go" "$D/"
cp "$Q/qualification-test.go.txt" "$D/zeros3_backlog_clrowners1182_test.go"
mkdir -p /tmp/zs-runtime1182
build(){ find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
 (cd "$D";go test -c "$@" -o "$B" *.go)> "$Q/$ST-build.txt" 2>&1;r=$?;echo "$r">"$Q/$ST-build.exit";test "$r" = 0 || exit "$r";}
run(){ find /tmp/zs135-gocache -type f -name '*-d' -size +1M -delete
 (cd "$D";GOTMPDIR=/tmp/zs-runtime1182 TMPDIR=/tmp/zs-runtime1182 GOGC="$1" "$B" -test.run "$2" -test.v -test.timeout=20m)> "$Q/$ST.txt" 2>&1;r=$?;echo "$r">"$Q/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B";}
ST=identity;build
(cd "$D";GOTMPDIR=/tmp/zs-runtime1182 TMPDIR=/tmp/zs-runtime1182 GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=20m)> "$Q/$ST.txt" 2>&1;r=$?;echo "$r">"$Q/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=qual;build;run 90 '^(TestDF45ProducerIdentity|TestBacklogCLROwners1182|TestBacklogOwners1182IO)$'
ST=race;build -race;export ZEROS3_BACKLOG_RACE_CORRECTNESS_ONLY=1;run 55 '^(TestBacklogCLROwners1182|TestBacklogOwners1182IO)$'

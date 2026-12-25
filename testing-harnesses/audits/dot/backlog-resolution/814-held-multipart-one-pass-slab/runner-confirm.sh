#!/bin/bash
W="$1";G="$2";P="$W/nsupload814-native";D=/tmp/zs-nsupload814-native;B=/tmp/zs-nsupload814-confirm.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_814_ROOT="$W"
test "$(cat "$P/race-panel.exit" 2>/dev/null)" = 0 && test "$(git hash-object "$D/zeros3.go")" = "$(cat "$P/engine-git.txt")" || exit 2
cp "$P/confirm-cpu.go.txt" "$D/zeros3_backlog_nsupload814_test.go"
(cd "$D";go test -c -o "$B" *.go)> "$P/confirm-build.txt" 2>&1;r=$?;echo "$r">"$P/confirm-build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^TestBacklogNSUpload814$' -test.v -test.timeout=20m)> "$P/confirm-panel.txt" 2>&1;r=$?;echo "$r">"$P/confirm-panel.exit";fi
cp "$P/zeros3_backlog_nsupload814_test.go" "$D/"
exit "$r"

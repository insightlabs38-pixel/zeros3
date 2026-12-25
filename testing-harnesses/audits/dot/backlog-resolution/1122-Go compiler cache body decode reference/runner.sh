#!/bin/bash
W="$1";G="$2";P="$W/gocachebody1122-study"
export GOTMPDIR="$P/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=90 GOCACHE=/tmp/zs135-gocache
(cd "$P";go build -o prog main.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";test "$r" = 0 || exit "$r"
"$P/prog" "$W/cacheidle1023-study/corpus">"$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";rm -f "$P/prog";exit "$r"

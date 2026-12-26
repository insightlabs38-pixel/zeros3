#!/bin/sh
# cli.sh ZEROS3 WORK: a tree's next generation by the command line alone, and what a script sees of refusals.
set -eu
Z=$1; W=$2; rm -rf "$W"; mkdir -p "$W/d"
E="-endpoint http://127.0.0.1:19300 -access-key lab -secret-key labsecret"
"$Z" serve -store "$W/s" -addr 127.0.0.1:19300 -access-key lab -secret-key labsecret >"$W/log" 2>&1 & P=$!
trap 'kill $P' EXIT; sleep 0.7
f() { python3 -c 'import json,sys;d=json.load(sys.stdin)
for k in sys.argv[1].split("."): d=d[k]
print(d)' "$1"; }
code() { set +e; "$@" >"$W/out" 2>&1; c=$?; set -e; echo "exit $c: $(tail -1 "$W/out" | cut -c1-170)"; }
echo one >"$W/d/conf"
T=$("$Z" tree create $E | f tree)
"$Z" tree sync $E "$W/d" "$T" >/dev/null
ID=$("$Z" stage create $E); F=$("$Z" stage tree $E "$ID" "$T")
echo two >"$W/d/conf"; "$Z" tree sync $E "$W/d" "$F" >/dev/null
echo "before: $("$Z" tree cat $E "$T" conf)"
D=$("$Z" stage check $E "$ID" | f prepared)
echo "commit: generation $("$Z" stage commit $E -prepared "$D" "$ID" | f commit.root.generation), conf $("$Z" tree cat $E "$T" conf)"
echo "again:  present $("$Z" stage commit $E "$ID" | f present)"
echo "trees left: $("$Z" tree list $E | grep -c '"tree"')"
"$Z" stage discard $E "$ID" >/dev/null
code "$Z" stage commit $E "$ID"
A=$("$Z" stage create $E); "$Z" stage tree $E "$A" "$T" >/dev/null
echo three >"$W/d/conf"; "$Z" tree sync $E "$W/d" "$T" >/dev/null
code "$Z" stage commit $E "$A"
"$Z" stage check $E "$A" >"$W/out" && echo "ready?" || echo "exit $?: check of a stage whose target moved"

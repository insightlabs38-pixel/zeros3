#!/bin/bash
# cli.sh ENGINE WORK: the commands of `zeros3 workspace`, on stopped stores and on a server, with their exit codes
set -eu
z=$(realpath "$1"); w=$2; rm -rf "$w"; mkdir -p "$w"; cd "$w"
j() { python3 -c "import json,sys; d=json.load(sys.stdin); print($1)"; }
is() { [ "$2" = "$3" ] && echo "ok: $1" || { echo "FAILED: $1: $2, want $3"; exit 1; }; }
mkdir d; seq 1 20000 > d/numbers; echo one > d/a
t=$($z tree import -store home d | j 'd["root"]["tree"]')
seq 1 500000 > disk; truncate -s 8M disk
v=$($z volume import -store home disk | j 'd["volume"] if "volume" in d else d["root"]["volume"]' 2>/dev/null || $z volume list -store home | tr -d '[]", \n')
app=$($z capture create -store home -name app conf=tree:$t disk=volume:$v | j 'd["series"]')
$z capture archive -store home -out app.tar $app > /dev/null
$z archive import -store away app.tar > /dev/null
$z workspace create -store home -name fix $app > w.json; W=$(j 'd["series"]' < w.json); T=$(j 'd["at"]["conf"][5:]' < w.json); V=$(j 'd["at"]["disk"][7:]' < w.json)
echo two | $z tree write -store home $T a > /dev/null
$z workspace diff -store home $W | j 'd["members"][0]["changes"][0]["path"], d["equal"]' > o; is "diff" "$(cat o)" "a False"
$z workspace export -store home -out w.tar $W > e.json; is "export saved the workspace first" "$(j 'd["capture"].split("@")[1]' < e.json)" 2
$z workspace inspect w.tar | j 'd["changes"]["members"][0]["changed"]' > o; is "inspect" "$(cat o)" 1
rc=0; $z archive verify w.tar 2> err || rc=$?; is "an archive command refuses it" "$rc $(grep -c 'workspace import' err)" "1 1"
rc=0; $z workspace import -store empty w.tar 2> err || rc=$?; is "no store" "$rc $(ls empty 2>/dev/null | wc -l)" "1 0"
$z workspace export -store home -full -out full.tar $W@2 > /dev/null; $z workspace import -store new full.tar > /dev/null; is "a new store from a whole file" "$($z tree cat -store new $T a)" two
mkdir x; $z tree import -store other x > /dev/null; rc=0; $z workspace import -store other w.tar 2> err || rc=$?; is "a store without the base" "$rc $(grep -c 'the base' err)" "1 1"
$z workspace import -store away w.tar | j 'd["status"]' > o; is "import" "$(cat o)" imported
is "the tree arrived" "$($z tree cat -store away $T a)" two
echo three | $z tree write -store away $T b > /dev/null
$z workspace export -store away -since 2 -out back.tar $W > /dev/null
$z workspace import -store home back.tar > /dev/null
echo ours | $z tree write -store home $t c > /dev/null
rc=0; $z workspace apply -store home $W > r.json || rc=$?
is "both changed files of the tree" "$rc $(j 'd["members"][0]["status"], d["members"][1]["status"]' < r.json)" "0 merged kept"
is "theirs and ours are there" "$($z tree cat -store home $t b; $z tree cat -store home $t c)" "three
ours"
echo four | $z tree write -store home $T a > /dev/null; echo mine | $z tree write -store home $t a > /dev/null
rc=0; $z workspace apply -store home $W > r.json || rc=$?
is "both changed one file" "$rc $(j 'd["members"][0]["conflicts"][0]["path"], d["conflicts"]' < r.json)" "3 a 1"
$z workspace apply -store home -take conf=theirs $W > r.json; is "with a side taken" "$($z tree cat -store home $t a; $z tree cat -store home $t c)" "four
ours"
$z serve -store home -addr 127.0.0.1:9212 2> log & p=$!; trap 'kill $p 2>/dev/null' EXIT
for i in $(seq 100); do $z workspace list -endpoint http://127.0.0.1:9212 > l.json 2>/dev/null && break; sleep 0.05; done
is "list, online" "$(j 'len(d)' < l.json)" 1
E="-endpoint http://127.0.0.1:9212"
echo more | $z tree write $E $T d > /dev/null
$z workspace save $E $W | j 'd["generation"]' > o; is "save" "$(cat o)" 5
$z workspace apply $E -plan $W | j 'd.get("capture"), d["members"][0]["status"]' > o; is "a plan changes nothing" "$(cat o)" "None merged"
$z workspace apply $E $W | j 'd["capture"]["applied"]["of"].split("@")[1]' > o; is "apply, online" "$(cat o)" 5
$z workspace update $E $W | j 'd["refused"] if "refused" in d else d["members"][0]["status"]' > o; is "what the application had of its own" "$(cat o)" taken
$z workspace export $E -compression gzip -out on.tar $W@5 > /dev/null; $z workspace import -store away on.tar > /dev/null; is "from a server" "$($z tree cat -store away $T d)" more
$z workspace delete $E $W | j 'd["trees_and_volumes"], d["captures"]' > o; is "delete" "$(cat o)" "2 6"
kill $p; wait $p || true; trap - EXIT
is "what was applied stays" "$($z tree cat -store home $t d)" more
for s in home away; do $z verify -store $s -deep > /dev/null; echo "ok: verify $s"; done

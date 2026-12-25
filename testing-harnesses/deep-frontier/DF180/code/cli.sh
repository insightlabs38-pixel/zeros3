#!/bin/bash
# The operator's way through a pool with real processes. cli.sh Z3 PIN_Z3 WORK (deleted first)
set -u
Z=$1 PIN=$2 W=$3; rm -rf "$W"; mkdir -p "$W"
export AWS_ACCESS_KEY_ID=AKIALAB180CLI AWS_SECRET_ACCESS_KEY=lab180lab180lab180lab180 NO_PROXY=127.0.0.1
declare -A P
up() { "${3:-$Z}" serve -store "$W/$1" -addr 127.0.0.1:$2 >>"$W/$1.log" 2>&1 & P[$1]=$!; for i in $(seq 200); do $Z probe -endpoint http://127.0.0.1:$2 >/dev/null 2>&1 && return; sleep .02; done; echo "no $1"; }
down() { kill ${P[$1]}; wait ${P[$1]} 2>/dev/null; }
say() { echo "== $*"; }
q() { python3 -I -c "import json,sys; d=json.load(sys.stdin); print($1)"; }
trap 'kill ${P[@]} 2>/dev/null' EXIT
u() { echo http://127.0.0.1:$1; }
mkdir "$W/files"; for i in $(seq 40); do head -c $((i*9000)) /dev/urandom >"$W/files/f$i"; done
cat "$W"/files/* >"$W/img"; truncate -s 8M "$W/img"; VOL=$($Z volume import -store "$W/src" "$W/img" | q 'd["volume"]')
TREE=$($Z tree import -store "$W/src" "$W/files" | q 'd.get("tree") or d["root"]["tree"]')
up src 19801; up a 19802; up b 19803; up c 19804; up old 19805 "$PIN"
say "a member of the pin's build is refused"; $Z pool create -name x -allow-shared-device a=$(u 19802) o=$(u 19805) 2>&1 | tail -1
say "domains on one device are refused";      $Z pool create -name x a=$(u 19802) b=$(u 19803) 2>&1 | tail -1
say create; $Z pool create -name lab -allow-shared-device a=$(u 19802) b=$(u 19803) c=$(u 19804) | q '[m["catalog"] for m in d["members"]]'
SER=$($Z capture create -endpoint $(u 19801) -name app disk=volume:$VOL conf=tree:$TREE | q 'd["series"]')
say "where it would go"; $Z pool put -at $(u 19803) -from $(u 19801) -dry-run capture:$SER | q '[(s["member"], s.get("chosen","")) for s in d[0]["scores"]]'
say put; $Z pool put -at $(u 19803) -from $(u 19801) capture:$SER | q 'd[0]["members"], [(m["to"], m["bytes_sent"], m["verified_bytes"]) for m in d[0]["moved"]]'
M=$($Z pool where -at $(u 19802) capture:$SER@1 | q '" ".join(m["name"] for m in d)'); say "where: $M"
say "source deleted"; down src; rm -rf "$W/src"
V=${M##* }; O=${M%% *}; declare -A N=([a]=19802 [b]=19803 [c]=19804)
say "$V: 512 bytes of its largest file damaged"
F=$(find "$W/$V" -type f -printf '%s %p\n' | sort -n | tail -1 | cut -d' ' -f2); S=$(stat -c %s "$F"); head -c 512 /dev/urandom | dd of="$F" bs=1 seek=$((S/2)) conv=notrunc status=none
$Z pool status -at $(u ${N[$O]}) >/dev/null; echo "status exits $?"; $Z pool status -at $(u ${N[$O]}) -deep >"$W/st"; echo "status -deep exits $?: $(q 'd["short"][0]["why"]' <"$W/st" | cut -c1-150)"
say "repair -from $O beside the server of $V"; $Z repair -h 2>&1 | grep -iE '^  -(from|store)' ; $Z repair -store "$W/$V" -from $(u ${N[$O]}) 2>&1 | tail -4 | cut -c1-200
$Z pool status -at $(u ${N[$O]}) -deep | q '"whole", d["whole"], "of", d["roots"]'
say "$V is lost"; down $V; rm -rf "$W/$V"; R=$(for x in a b c; do [ $x = $V ] || echo $x; done | tr '\n' ' ')
H=$($Z pool status -at $(u ${N[$O]}) 2>/dev/null | q 'd["home"]'); [ "$H" != "$V" ] || $Z pool home -at $(u ${N[$O]}) -unreachable $O
$Z pool repair -at $(u ${N[$O]}) 2>&1 | tail -1 | cut -c1-160
$Z pool lost -at $(u ${N[$O]}) $V >/dev/null; $Z pool repair -at $(u ${N[$O]}) | q '[(m["from"], m["to"], m["bytes_sent"]) for m in d]'
$Z pool status -at $(u ${N[$O]}) -deep | q '"whole", d["whole"], "of", d["roots"], d["notes"]'
say "back into a new store, by the ordinary restore"; up new 19806; $Z pool get -at $(u ${N[$O]}) -to $(u 19806) | q 'len(d)'; down new
$Z capture restore -store "$W/new" -out "$W/back" $SER >/dev/null; diff -r "$W/files" "$W/back/conf" -x .zeros3 && cmp "$W/img" "$W/back/disk.img" && echo equal
$Z verify -deep -store "$W/new" | tail -1
say forget; $Z pool forget -at $(u ${N[$O]}) capture:$SER; for x in $R; do $Z capture list -endpoint $(u ${N[$x]}); done
say "the pin's build reads a member"; X=${R%% *}; down $X; $PIN verify -deep -store "$W/$X" | tail -1

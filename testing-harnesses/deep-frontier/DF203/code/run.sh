#!/bin/bash
# run.sh NAME AGED_STORE NEW_BIN PIN_BIN REAPER ROUNDS: the arms of HOLDOUT.md on copies of AGED_STORE; JSON lines on stdout
n=$1 aged=$2 new=$3 pin=$4 reaper=$5 rounds=$6
here=$(cd "$(dirname "$0")" && pwd); srv=$here/../../DF196/code/srv.sh; w=$(mktemp -d); port=9310; ep=http://127.0.0.1:$port
arm() { # round arm mode bin probe
  local s=$w/$2.$5
  rm -rf "$s" "$s.log"; cp -a "$aged" "$s"; sync
  local p; p=$(bash "$srv" "$4" "$s" $port) || { tail "$s.log" >&2; exit 1; }
  if [ "$5" = 1 ]; then
    "$reaper" probe $ep 1500 | sed "s/^{/{\"set\":\"$n\",\"round\":$1,\"beside\":\"nothing, $2\",/"
    "$reaper" probe $ep 1500 >"$w/probe" & sleep .2
    "$reaper" $3 $ep "$p" set 30 2 >/dev/null
    wait $!; sed "s/^{/{\"set\":\"$n\",\"round\":$1,\"beside\":\"$2\",/" "$w/probe"
  else
    sleep .3
    "$reaper" $3 $ep "$p" set 30 2 | sed "s/^{/{\"set\":\"$n\",\"round\":$1,/"
    "$reaper" list $ep set >"$w/$2.list"
  fi
  kill "$p"; while kill -0 "$p" 2>/dev/null; do sleep .02; done
}
for r in $(seq "$rounds"); do
  arm "$r" rules rules "$new" 0; arm "$r" client reap "$pin" 0
  cmp "$w/rules.list" "$w/client.list" && echo "{\"set\":\"$n\",\"round\":$r,\"versions_left\":$(wc -l <"$w/rules.list"),\"same\":true}"
  arm "$r" rules rules "$new" 1; arm "$r" client reap "$pin" 1
done
for a in rules client; do
  b=$new; [ $a = client ] && b=$pin
  "$b" gc -store "$w/$a.0" -apply >/dev/null && "$b" repack -store "$w/$a.0" -apply -max-live-percent 100 >/dev/null && "$b" gc -store "$w/$a.0" -apply >/dev/null
  ok=$("$b" verify -deep -store "$w/$a.0" | grep -c 'result *OK')
  echo "{\"set\":\"$n\",\"arm\":\"$a\",\"settled_bytes\":$(du -sB1 "$w/$a.0" | cut -f1),\"verified\":$ok}"
done
rm -rf "$w"

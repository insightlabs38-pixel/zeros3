#!/bin/bash
# ab2.sh ROUNDS: interleaved arms; each: export alone, then export with S3 GETs beside it (small: 1 client of 64 KiB, mid: 2 of 16 MB)
. ./env.sh
W=$(python3 -c "import json;print(json.load(open('w.json'))['series'])")
US=$(cat us.url); UM=$(cat um.url)
for r in $(seq $1); do
 for e in pin:/tmp/zs3pin lent:/tmp/zs3new nocheck:/tmp/zs3all; do
  name=${e%%:*}; bin=${e#*:}
  pkill -f "serve -store s1"; sleep 0.5; $bin serve -store s1 -addr 127.0.0.1:9240 > s1.log 2>&1 & sp=$!; sleep 2; kill -0 $sp || exit 1
  rm -f x.tar; python3 ru.py "r$r $name export alone" $bin workspace export -endpoint http://127.0.0.1:9240 -out x.tar $W@2
  cmp -s x.tar o1.tar && echo "{\"label\":\"r$r $name identical alone\"}"
  python3 load.py "$US" 1 4 "r$r $name noexport small"
  rm -f x.tar; python3 ru.py "r$r $name export loaded" $bin workspace export -endpoint http://127.0.0.1:9240 -out x.tar $W@2 > ex.json & ep=$!
  sleep 2; python3 load.py "$US" 1 6 "r$r $name export small"; python3 load.py "$UM" 2 6 "r$r $name export mid"
  wait $ep; cat ex.json; cmp -s x.tar o1.tar && echo "{\"label\":\"r$r $name identical loaded\"}"
  grep VmHWM /proc/$sp/status | awk -v l="r$r $name" '{print "{\"label\":\""l" server_hwm_mb\",\"v\":"$2/1024"}"}'
  curl -s "${A[@]}" http://127.0.0.1:9240/_zeros3/v1/info | python3 -c "import json,sys;d=json.load(sys.stdin);print(json.dumps({'label':'r$r $name host','host':d.get('host')}))"
  kill $sp; wait $sp 2>/dev/null
 done
done

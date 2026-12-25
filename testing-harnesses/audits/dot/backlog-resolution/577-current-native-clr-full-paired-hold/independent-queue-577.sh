#!/bin/bash
W="$1";P="$W/clrfull577-study";export GOMAXPROCS=2 GOGC=90 ZEROS3_BACKLOG_574_ROOT="$W/clr112-corpus"
echo "unit=577 start=$(date -u +%FT%TZ)"
sha256sum /tmp/zs-clrslots574-stock.test /tmp/zs-clrslots574.test > "$P/binaries.sha256"
for round in 0 1 2 3;do
 for dll in newtonsoft.json-13.0.2.dll newtonsoft.json-13.0.3.dll newtonsoft.json-13.0.4.dll system.text.json-8.0.5.dll system.text.json-8.0.6.dll;do
  for k in 0 1;do
   arm=$(( (round+k)%2 ));if [ "$arm" = 0 ];then b=/tmp/zs-clrslots574-stock.test;d=/tmp/zs-clrslots574-stock;else b=/tmp/zs-clrslots574.test;d=/tmp/zs-clrslots574-native;fi
   (cd "$d";"$b" -test.run "^TestBacklogCLRSlots574$/^$dll$" -test.v -test.timeout=10m) > "$P/round-$round-$dll-arm$arm.txt" 2>&1
   r=$?;echo "$r">"$P/round-$round-$dll-arm$arm.exit";if [ "$r" != 0 ];then echo "unit=577 terminal exit=$r";exit "$r";fi
  done
 done
done
echo "unit=577 terminal=$(date -u +%FT%TZ) exit=0"

#!/bin/bash
# held-out lifecycle (H5): the frozen held-out histories rebuilt with protection maintained online from step 0
B=/home/user/f47bin/f47lab-fold.test; D=/home/user/data
run() { name=$1; cfg=$2; shift 2; rm -rf $D/lifeho-$name; mkdir -p $D/lifeho-$name; env "$@" F47_CFG="$cfg" $B -test.run TestF47Build -test.v -test.timeout 0 > $D/lifeho-$name/build.log 2>&1; echo "$name exit $? $(tail -1 $D/lifeho-$name/build.log)"; }
for spec in "L8m1:{\"k\":8,\"m\":1}" "L8m2:{\"k\":8,\"m\":2}" "D4k2m2:{\"k\":2,\"m\":2,\"domains\":[\"DOMS/d0\",\"DOMS/d1\",\"DOMS/d2\",\"DOMS/d3\"]}"; do
  sname=${spec%%:*}; p=${spec#*:}
  for st in libuv pg syn; do
    out=$D/lifeho-$st-$sname; p2=${p//DOMS/$out/doms}
    case $st in
      libuv) cfg="{\"name\":\"libuv\",\"real_dir\":\"$D/hist-libuv\",\"out\":\"$out\",\"keep\":3,\"seals\":4,\"snap_every\":5,\"protect\":$p2}";;
      pg) cfg="{\"name\":\"pg\",\"real_dir\":\"$D/hist-pg\",\"out\":\"$out\",\"keep\":3,\"seals\":4,\"snap_every\":3,\"protect\":$p2}";;
      syn) cfg="{\"name\":\"syn\",\"out\":\"$out\",\"keep\":3,\"seals\":4,\"snap_every\":4,\"protect\":$p2,\"syn\":{\"objects\":800,\"median\":262144,\"sigma\":1.2,\"cap\":50331648,\"steps\":10,\"modify\":0.15,\"delete\":0.05,\"add\":0.05,\"seed\":2}}";;
    esac
    run $st-$sname "$cfg"
  done
done
echo lifedone

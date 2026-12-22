#!/bin/bash
# lifecycle builds: the same history with protection maintained by online maintenance from the first step
B=/home/user/f47bin/f47lab-cand2.test; D=/home/user/data
run() { name=$1; cfg=$2; shift 2; rm -rf $D/life-$name; mkdir -p $D/life-$name; env "$@" F47_CFG="$cfg" $B -test.run TestF47Build -test.v -test.timeout 0 > $D/life-$name/build.log 2>&1; echo "$name exit $? $(tail -1 $D/life-$name/build.log)"; }
for spec in "L8m1:{\"k\":8,\"m\":1}" "L8m2:{\"k\":8,\"m\":2}" "D4k2m2:{\"k\":2,\"m\":2,\"domains\":[\"DOMS/d0\",\"DOMS/d1\",\"DOMS/d2\",\"DOMS/d3\"]}"; do
  sname=${spec%%:*}; p=${spec#*:}
  for st in git lua syndev; do
    doms=$D/life-$st-$sname/doms; p2=${p//DOMS/$doms}
    case $st in
      git) cfg="{\"name\":\"git\",\"real_dir\":\"$D/hist-git\",\"out\":\"$D/life-git-$sname\",\"keep\":3,\"seals\":4,\"snap_every\":4,\"protect\":$p2}";;
      lua) cfg="{\"name\":\"lua\",\"real_dir\":\"$D/hist-lua\",\"out\":\"$D/life-lua-$sname\",\"keep\":3,\"seals\":4,\"snap_every\":5,\"protect\":$p2}";;
      syndev) cfg="{\"name\":\"syndev\",\"out\":\"$D/life-syndev-$sname\",\"keep\":3,\"seals\":4,\"snap_every\":4,\"protect\":$p2,\"syn\":{\"objects\":1500,\"median\":65536,\"sigma\":1.5,\"cap\":33554432,\"steps\":12,\"modify\":0.1,\"delete\":0.03,\"add\":0.05,\"seed\":1}}";;
    esac
    run $st-$sname "$cfg"
  done
done
echo done

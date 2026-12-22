#!/bin/bash
# held-out store builds on the pin engine (FROZEN.md), one at a time
B=/home/user/f47bin/f47lab-pin.test; D=/home/user/data
run() { name=$1; cfg=$2; shift 2; rm -rf $D/ho-$name; mkdir -p $D/ho-$name; env "$@" F47_CFG="$cfg" $B -test.run TestF47Build -test.v -test.timeout 0 > $D/ho-$name/build.log 2>&1; echo "$name exit $? $(tail -1 $D/ho-$name/build.log)"; }
run libuv '{"name":"libuv","real_dir":"/home/user/data/hist-libuv","out":"/home/user/data/ho-libuv","keep":3,"seals":4,"snap_every":5}'
run zlib '{"name":"zlib","real_dir":"/home/user/data/hist-zlib","out":"/home/user/data/ho-zlib","keep":3,"seals":4,"snap_every":5,"offload":true}'
run pg '{"name":"pg","real_dir":"/home/user/data/hist-pg","out":"/home/user/data/ho-pg","keep":3,"seals":4,"snap_every":3}'
run libuvdb '{"name":"libuvdb","real_dir":"/home/user/data/hist-libuvdb","out":"/home/user/data/ho-libuvdb","keep":3,"seals":1,"snap_every":5}'
run zlibauth '{"name":"zlibauth","real_dir":"/home/user/data/hist-zlib","out":"/home/user/data/ho-zlibauth","keep":3,"seals":4,"snap_every":5}' ZEROS3_G1_RETIRE_ALL=1
run syn '{"name":"syn","out":"/home/user/data/ho-syn","keep":3,"seals":4,"snap_every":4,"syn":{"objects":800,"median":262144,"sigma":1.2,"cap":50331648,"steps":10,"modify":0.15,"delete":0.05,"add":0.05,"seed":2}}'
echo done

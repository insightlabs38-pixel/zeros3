#!/bin/bash
# dev store builds (F47); one at a time
B=/home/user/f47bin/f47lab.test; D=/home/user/data
run() { name=$1; cfg=$2; shift 2; mkdir -p $D/st-$name; env "$@" F47_CFG="$cfg" $B -test.run TestF47Build -test.v -test.timeout 0 > $D/st-$name/build.log 2>&1; echo "$name exit $? $(tail -1 $D/st-$name/build.log)"; }
run lua '{"name":"lua","real_dir":"/home/user/data/hist-lua","out":"/home/user/data/st-lua","keep":3,"seals":4,"snap_every":5,"offload":true}'
run luadb '{"name":"luadb","real_dir":"/home/user/data/hist-luadb","out":"/home/user/data/st-luadb","keep":3,"seals":1,"snap_every":5}'
run luaauth '{"name":"luaauth","real_dir":"/home/user/data/hist-lua","out":"/home/user/data/st-luaauth","keep":3,"seals":4,"snap_every":5}' ZEROS3_G1_RETIRE_ALL=1
run syndev '{"name":"syndev","out":"/home/user/data/st-syndev","keep":3,"seals":4,"snap_every":4,"syn":{"objects":1500,"median":65536,"sigma":1.5,"cap":33554432,"steps":12,"modify":0.1,"delete":0.03,"add":0.05,"seed":1}}'

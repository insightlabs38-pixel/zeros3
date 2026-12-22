#!/bin/bash
# order.sh BIN STORE: offline maintenance first, then optimize, then maintenance again; packed bytes after each stage
S=$(dirname $(readlink -f $0)); z=$S/bin/zeros3-$1; d=$S/w/ord-$1-$2; rm -rf $d; cp -r $S/st/$2 $d
sz() { du -sB1 --exclude=plan-cache $d | cut -f1; }
m() { $z gc -store $d -apply; $z repack -store $d -apply -recompress -max-live-percent 100; $z compact -store $d -apply; $z gc -store $d -apply; }
m > $S/out/ord.log 2>&1; a=$(sz); $z authority optimize -store $d -apply > $S/out/ord-opt.json 2>>$S/out/ord.log; m >> $S/out/ord.log 2>&1; b=$(sz)
python3 -c "
import json;j=json.load(open('$S/out/ord-opt.json'));p=j['planned'];print('%-6s %-14s compacted %8d optimized+maintained %8d | deltas %s applied %s'%('$1','$2',$a,$b,p.get('deltas'),j['applied']))"

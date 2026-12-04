#!/usr/bin/env bash
set -euo pipefail
go=$1
export GOMAXPROCS=4 ZEROS3_FB16_SCALE=1000000
./native-stock.test -test.v -test.timeout=3m -test.run '^TestFB16ProjectionWireScale$' > logs/stock-million.log 2>&1
(cd final; "$go" test -count=1 -timeout=3m -v -run '^TestFB16ProjectionWireScale$' .) > logs/final-million.log 2>&1
python3 - <<'PY'
from pathlib import Path
import re
def read(p):
 s=Path(p).read_text();assert '\nPASS\n' in s
 return [m.group(0) for m in re.finditer(r'differences=\d+ application_bytes=\d+ bytes_per_change=\S+ rounds=\d+ peer_requests=\d+ strict=(?:true|false)',s)]
a=read('logs/stock-million.log');b=read('logs/final-million.log')
assert len(a)==len(b)==4 and a==b,(a,b)
print(*a,sep='\n')
PY

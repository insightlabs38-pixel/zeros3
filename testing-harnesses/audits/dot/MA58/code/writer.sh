#!/bin/bash
set -euo pipefail
python3 code/variants.py base/zeros3.go tmp/blobwrite.go blobwrite
gofmt -w tmp/blobwrite.go
diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go tmp/blobwrite.go >patches/blobwrite.patch || [ "$?" = 1 ]
for m in stock blobwrite;do
 mkdir -p "tmp/writer-$m"
 if [ "$m" = stock ];then p=base/zeros3.go;else p=tmp/blobwrite.go;fi
 python3 - "$p" "tmp/writer-$m/writer.go" <<'PY'
from pathlib import Path
import re
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type rgBlob struct')
b=s.index('// deltaOpt prices an envelope',a)
k=[]
for x in ('xdPieceSize','authAlignFill'):
    n=re.findall(r'^\s*(?:const\s+)?'+x+r'\s*=\s*([^/\n]+)',s,re.M)
    assert len(n)==1,(x,n)
    k.append('const '+x+' = '+n[0].strip())
Path(sys.argv[2]).write_text('package main\n'+'\n'.join(k)+'\n'+s[a:b])
PY
 cp code/writer_test.go "tmp/writer-$m/"
 set +e
 (cd "tmp/writer-$m";go test -v -count=1 writer.go writer_test.go) >"raw/writer-$m.txt" 2>&1
 rc=$?
 set -e
 if [ "$m" = stock ];then test "$rc" = 1;grep -q 'count mismatch with intact payload' raw/writer-stock.txt;else test "$rc" = 0;fi
done
# Verify full single-file compilation under the same closed source, as well.
go build -trimpath -o tmp/zeros3-ma58-blobwrite tmp/blobwrite.go
sha256sum tmp/blobwrite.go tmp/zeros3-ma58-blobwrite >raw/writer-standalone.sha256

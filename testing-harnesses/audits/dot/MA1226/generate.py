from pathlib import Path
import re, subprocess
p=Path(__file__).resolve().parent
sources=[p.parent/'ma1215/src/zeros3.go',p.parent/'recovery-df6970/src/zeros3.go',p.parent/'ma1222/src/zeros3.go']
f=[]
for j,path in enumerate(sources):
 t=p/f'tmp/base{j}.go'
 t.write_text(re.sub(r'^const rgProducerSource = "[0-9a-f]{64}"$', 'const rgProducerSource = ""',path.read_text(),flags=re.M))
 f.append(str(t))
s=subprocess.check_output(['git','merge-file','-p',*f],text=True)
(p/'src/zeros3.go').write_text(s)
stock=sources[1].read_text()
a=stock.index('func buildRemoteReadIndex(')
b=stock.index('\n// parseRemoteReadIndex',a)
(p/'src/ma1226_stock_test.go').write_text('package main\nimport("crypto/sha256";"encoding/hex";"encoding/binary";"fmt";"io";"slices")\n'+stock[a:b].replace('func buildRemoteReadIndex(', 'func ma1226StockBuildRemoteReadIndex(',1))

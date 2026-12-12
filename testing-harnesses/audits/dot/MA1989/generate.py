from pathlib import Path
import sys
p=Path(sys.argv[1]); base=Path(sys.argv[2]).read_text();n=p.read_text()
a=base.index('func verifyRemoteObjects('); b=base.index('// ---- backup records',a)
source=base[a:b].replace('verifyRemoteObjects(', 'ma1989StockVerifyRemoteObjects(').replace('verifyRemoteObject(', 'ma1989StockVerifyRemoteObject(').replace('tailWriter','ma1989StockTail')
p.write_text(n+'\n'+source)

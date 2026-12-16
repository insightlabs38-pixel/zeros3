from pathlib import Path
import sys
p,q,append=map(Path,sys.argv[1:])
old=p.read_text()
i=old.index('\tfixed := ')
j=old.index('\tfor _, warm := ',i)
fixture=old[i:j]
s=append.read_text()
assert s.count('/* STOCK_FIXTURE */')==1
q.write_text(s.replace('/* STOCK_FIXTURE */',fixture))

from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def mark(sig,code):
 global s
 p=s.index(sig)
 k=s.index('{\n',p)+2
 s=s[:k]+'\t'+code+'.Add(1)\n'+s[k:]
mark('func openPackMode(', 'opens129')
mark('func scanPackLayout(', 'layout129')
Path(sys.argv[2]).write_text(s)

from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text().replace('TestMA4544VerifiedColdIndexWork','TestMA4550NativeIndexShape')
for name in ('fmt','path/filepath','reflect','sync','sync/atomic','time'):
    s=s.replace('"'+name+'"\n','')
s=s[:s.index('\tvar head [packHeaderSize]byte')]+'\tcompareShape4550(t,wire,want)\n}\n'
dst.write_text(s)

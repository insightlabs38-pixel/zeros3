from pathlib import Path
import sys
p,q,o=map(Path,sys.argv[1:])
def decl(path):
 s=path.read_text()
 a=s.index('func nsParseUUID(');b=s.index('\nfunc nsAppendUUID',a)
 return s[a:b]
o.write_text('package main\nimport "encoding/hex"\n'+decl(p).replace('nsParseUUID','parseLegacy')+decl(q).replace('nsParseUUID','parseCandidate'))

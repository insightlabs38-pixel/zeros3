from pathlib import Path
r=Path(__file__).resolve().parent
s=(r/'src'/'zeros3.go').read_text()
a=s.index('func selectNativeDictKeep(')
b=s.index('// verifyPacks adds',a)
t=s[a:b]
assert t.count('func selectNativeDictKeep(')==1
x='keep *packDict, bonus int64) *packDict {'
assert t.count(x)==1
t=t.replace('func selectNativeDictKeep(','func ma1573PickAtWidth(',1).replace(x,'keep *packDict, bonus int64, width uint8) *packDict {')
assert t.count('nativeBlockLog')==2
t=t.replace('nativeBlockLog','width')
(r/'src'/'ma1573_generated.go').write_text('package main\nimport("bytes";"crypto/sha256";"slices";"sync")\n'+t)

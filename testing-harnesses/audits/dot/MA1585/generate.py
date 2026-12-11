from pathlib import Path
r=Path(__file__).resolve().parent
p=r/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func journalBlockHashesN(')
b=s.index('// journalLastCRC',a)
ref=s[a:b].replace('func journalBlockHashesN(', 'func ma1585Reference(',1)
candidate=(r.parent/'ma1583'/'src'/'zeros3.go').read_text()
start=candidate.index('func ma1583Lean(')
end=candidate.index('// journalLastCRC',start)
lean=candidate[start:end].replace('func ma1583Lean(','func journalBlockHashesN(',1)
assert 'if reuse==len(out){return out,nil}' in lean
p.write_text(s[:a]+lean+s[b:])
a=s.index('func readJournalCursorJ1(')
b=s.index('func journalCursorDigest(',a)
cur=s[a:b].replace('func readJournalCursorJ1(','func ma1585ReferenceCursor(',1).replace('journalBlockHashesN(', 'ma1585Reference(')
header='package main\nimport ("cmp";"encoding";"encoding/hex";"errors";"crypto/sha256";"io";"runtime";"sync")\n'
(r/'src'/'ma1585_reference_test.go').write_text(header+ref+cur)

from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1172/src/zeros3.go').read_text()
s=s.replace('ma1172Scratch ma1172CoverWork','smallCoverWork *coverPackWork')
s=s.replace('ma1172CoverWork','coverPackWork')
a='''  ma1172Calls.Add(1)
  ma1172Bytes.Store(int64(2*cap(w.freq)+2*cap(w.last)+cap(w.buf)))
'''
assert s.count(a)==1
s=s.replace(a,'',1)
a='''var w *coverPackWork
 if ma1172On.Load(){w=&comp.ma1172Scratch}
 data:=coverPackDictWithWork(sample(train,smallContextSample),smallContextBytes,w)'''
assert s.count(a)==1
s=s.replace(a,'''if comp.smallCoverWork == nil {
   comp.smallCoverWork = new(coverPackWork)
 }
 data:=coverPackDictWithWork(sample(train,smallContextSample),smallContextBytes,comp.smallCoverWork)''',1)
a='type coverPackWork struct'
s=s.replace(a,'''// coverPackWork is scratch owned by one small-record maintenance encoder.
 // It never aliases an emitted dictionary and is not shared across workers.
'''+a,1)
assert 'ma1172' not in s
(p/'src/zeros3.go').write_text(s)

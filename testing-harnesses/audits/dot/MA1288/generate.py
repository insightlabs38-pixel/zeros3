from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1283/src/zeros3.go').read_text().replace('ma1283','ma1288')
a='if prepared != nil && ma1288Mode == 2 {'
assert s.count(a)==1
s=s.replace(a,'if prepared != nil && ma1288Mode >= 2 {')
a='view := bytes.NewReader(prepared)'
assert s.count(a)==1
s=s.replace(a,'''var view io.ReaderAt=bytes.NewReader(prepared)
  if ma1288Mode==3 {view=&ma1288CooperativeAt{base:view}}
''')
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1283/src/ma1283_test.go').read_text().replace('ma1283','ma1288').replace('MA1283','MA1288').replace('ForegroundWithOverlap','CooperativeForeground')
a='type ma1288PeerResult struct'
i=t.index(a)
t=t[:i]+'''type ma1288CooperativeAt struct{base io.ReaderAt; since int}
func(a *ma1288CooperativeAt)ReadAt(p []byte,off int64)(int,error){
 n,e:=a.base.ReadAt(p,off)
 a.since+=n
 if a.since>=256<<10 {a.since=0;runtime.Gosched()}
 return n,e
}
'''+t[i:]
a='arm := range 2'
assert t.count(a)==1
t=t.replace(a,'arm := range 3').replace('1 + (pair+arm)%2','1 + (pair+arm)%3')
assert '1 + (pair+arm)%3' in t
t=t.replace('index_wait=%d index_file=%d",','index_wait=%d index_file=%d gc=%d gc_pause=%d",')
t=t.replace('ma1288WaitNS, indexFile)','ma1288WaitNS, indexFile, y.NumGC-x.NumGC, y.PauseTotalNs-x.PauseTotalNs)')
assert 'gc_pause=%d' in t and 'y.NumGC-x.NumGC' in t
(p/'src/ma1288_test.go').write_text(t)

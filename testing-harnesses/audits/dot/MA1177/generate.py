from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
a=s.index('func (s *Store) tierStatus(')
b=s.index('\n}',a)+2
f=s[a:b]
a1='scan, err := s.scanChunkFiles(rr.ReferencedChunks)'
assert f.count(a1)==1
f=f.replace(a1,'''mode:=ma1177Mode.Load()
 var scan fileScanTotals;var err error
 if mode==2||mode==3{scan,err=walkFileBytes(filepath.Join(s.root,"chunks"),func(string)bool{return false})}else{scan,err=s.scanChunkFiles(rr.ReferencedChunks)}''')
a1='usages := s.packUsages(rr.live())'
assert f.count(a1)==1
f=f.replace(a1,'''var usages []packUsage
 if mode==1||mode==3{usages=s.packUsagesLive(rr.liveSet())}else{usages=s.packUsages(rr.live())}''')
s=s[:a]+f+s[b:]
(p/'src/zeros3.go').write_text(s)

from pathlib import Path
p=Path(__file__).resolve().parent
r=p.parent
s=(r/'ma1143/src/zeros3.go').read_text()
assert s.count('ma1143Reserve.Load() && ')==1
s=s.replace('ma1143Reserve.Load() && ','',1).replace('ma1143ReadKnown','repReadRootKnownSize')
(p/'src/zeros3.go').write_text(s)
t=(r/'ma1143/src/ma1143_test.go').read_text().replace('ma1143','ma1145').replace('MA1143','MA1145').replace('ma1145ReadKnown','repReadRootKnownSize')
for line in ('"runtime"','"sync/atomic"','"syscall"','var ma1145Reserve atomic.Bool'):
 assert t.count(line)==1,line
 t=t.replace(line,'',1)
a=t.index('func ma1145CPU');b=t.index('\ntype ma1145Terminal',a)
t=t[:a]+t[b:]
a=t.index('defer ma1145Reserve.Store(false)');b=t.index('if l.s.rep.fallbacks.Load() != before',a)
t=t[:a]+'''for z,x:=range bank{
  c.purge()
  if b:=read(x.key,0,0);!bytes.Equal(b,x.data){t.Fatal("cold whole bytes differ",z)}
  for j:=0;j<24;j++{
   c.purge()
   p:=(17+j*207031)%(len(x.data)-4096)
   if b:=read(x.key,p,4096);!bytes.Equal(b,x.data[p:p+4096]){t.Fatal("signed bytes differ",z,j)}
  }
 }
 t.Log("signed=72 whole=3")
 '''+t[b:]
(p/'src/ma1145_test.go').write_text(t)

from pathlib import Path
import re,subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2378'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text().replace('TestMA2378PipelinedClientReturn','TestMA2384PipelinedClientReturn').replace('MA2378 row','MA2384 row')
def sub(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
sub('for rep:=range 4{','for rep:=range 1{')
sub('for arm:=range 3{','for arm:=range 1{')
sub('mode:=(rep+arm)%3;ma2374Mode.Store(uint32(mode))','mode:=rep+arm')
sub(';ma2374Mode.Store(0)','')
sub('      ps,pt:=ma2374PipeStarts.Load(),ma2374PartialTries.Load()','''      _,man,e:=store.headServed("b","body");mustOK(t,e)
      cr:=store.newStreamReader(man,byteRange{4093,4093+(5<<20)-1})
      if _,ok:=cr.(*pipeReader);!ok{t.Fatal("fixture did not activate pipeReader")}
      cr.close()''')
a=s.index('      npipe,npartial:=ma2374PipeStarts')
z=s.index('      t.Logf(',a)
s=s[:a]+'''      if delta.Gets==0{t.Fatal("cold backend not exercised")}
'''+s[z:]
sub(' pipe=%d partial=%d','')
sub('len(want),npipe,npartial,delta.Gets','len(want),delta.Gets')
assert 'ma2374Mode' not in s and 'ma2374PipeStarts' not in s
d.write_text(s)

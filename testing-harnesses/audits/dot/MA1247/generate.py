from pathlib import Path
from subprocess import run
p=Path(__file__).resolve().parent
q=p/'src/zeros3.go'
base=(p.parent/'ma1244/generate.py').read_text()
base=base.replace("(p/'src/ma1244_test.go').write_text(t)","(p/'src/seed_test.go').write_text(t)")
(p/'srcgen.py').write_text(base)
run(['python3',str(p/'srcgen.py')],check=True)
s=q.read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('limit!=nil && method==http.MethodGet && limit.urls[rawURL]{','''limit!=nil && method==http.MethodGet {
    marked,_:=ctx.Value(ma1247ScanKey{}).(bool)
    if rawURL==limit.same{
     if marked{limit.sameScan.Add(1)}else{limit.sameForeground.Add(1)}
    }
    if marked{''')
one('''case <-ctx.Done(): return ctx.Err()
    }
  }
  select{
  case r.sem''','''case <-ctx.Done(): return ctx.Err()
    }
    }
  }
  select{
  case r.sem''')
one('''ctx, cancel := context.WithCancel(context.Background())
	if f.seed''','''ctx, cancel := context.WithCancel(context.WithValue(context.Background(),ma1247ScanKey{},true))
	if f.seed''')
one('''	return f.body.readAt(f.File, p, off, f.cached)''',''' if !f.cached{
    return f.body.readAtCtx(context.WithValue(context.Background(),ma1247ScanKey{},true),f.File,p,off,false)
 }
 return f.body.readAt(f.File, p, off, f.cached)''')
q.write_text(s)
k=p/'src/seed_test.go'
t=k.read_text().replace('ma1244','ma1247').replace('MA1244OriginReserve','MA1247SharedPackReserve')
k.unlink()
x='type ma1247Gate struct{urls map[string]bool;scan chan struct{};hits atomic.Int64}'
assert t.count(x)==1
t=t.replace(x,'type ma1247ScanKey struct{}\ntype ma1247Gate struct{same string;scan chan struct{};hits,sameScan,sameForeground atomic.Int64}')
q.write_text(s.replace('ma1244','ma1247'))
a=t.index(' targets=append(targets,wide[:3]...)')
b=a+len(' targets=append(targets,wide[:3]...)')
t=t[:b]+'''
 _,man,e:=s.HeadObject("b","foreground");mustOK(t,e)
 if len(man.Chunks)==0{t.Fatal("missing physical foreground body")}
 sum,e:=decodeHexSHA256(man.Chunks[0].SHA256);mustOK(t,e)
 st:=s.packSnap();loc,ok:=st.lookup(sum)
 if !ok{t.Fatal("foreground record not packed")}
 sharedPath:=st.packs[loc.pack].path
 if remoteBodyAt(sharedPath)==nil{t.Fatal("foreground pack not remote")}
 found:=false
 for _,p:=range targets{found=found||p.path==sharedPath}
 if !found{
  for _,p:=range all{if p.path==sharedPath{targets=append(targets,p);found=true;break}}
 }
 if !found{t.Fatal("same-pack scan control not selected")}
'''+t[b:]
t=t.replace('{{0,32},{3*time.Millisecond,32},{3*time.Millisecond,0}}','{{3*time.Millisecond,32},{12*time.Millisecond,32}}')
a=t.index('     urls:=map[string]bool{}')
b=t.index('\n    }',a)
t=t[:a]+'''     b:=remoteBodyAt(sharedPath)
     if b==nil{t.Fatal("shared pack URL missing")}
     ma1247Limit.Store(&ma1247Gate{same:rs.objectURL(b.side.Key,""),scan:make(chan struct{},remoteFanout-(mode-1))})'''+t[b:]
t=t.replace('hits:=int64(0)','hits,marked,unmarked:=int64(0),int64(0),int64(0)')
t=t.replace('hits=cap.hits.Load();if len(cap.scan)!=0||hits==0{t.Fatal("reserve gate missed or leaked",hits)}',
'''hits,marked,unmarked=cap.hits.Load(),cap.sameScan.Load(),cap.sameForeground.Load()
     if len(cap.scan)!=0||hits==0||marked==0||unmarked==0{t.Fatal("same-pack classification or release was not exercised",hits,marked,unmarked)}''')
t=t.replace('gate_hits=%d','gate_hits=%d same_scan=%d same_foreground=%d').replace('last.Nanoseconds(),hits)', 'last.Nanoseconds(),hits,marked,unmarked)')
(p/'src/ma1247_test.go').write_text(t)

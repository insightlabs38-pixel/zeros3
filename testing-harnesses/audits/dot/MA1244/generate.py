from pathlib import Path
from shutil import copyfile
from subprocess import run
p=Path(__file__).resolve().parent
q=p/'src/zeros3.go'
folder=p.parent/'ma1238'
src=(folder/'generate.py').read_text().replace("parent/'src/zeros3.go'","parent/'src/zeros3.go'")
temp=p/'srcgen.py'
temp.write_text(src)
run(['python3',str(temp)],check=True)
s=q.read_text()
a=s.index('func (r *remoteStore) do(')
b=s.index('func (r *remoteStore) once(',a)
r=s[a:b]
before='''		select {
		case r.sem <- struct{}{}:
		case <-ctx.Done():
			return ctx.Err()
		}'''
assert r.count(before)==1
r=r.replace(before,'''  putBack:=func(){}
  if limit:=ma1244Limit.Load();limit!=nil && method==http.MethodGet && limit.urls[rawURL]{
    select{
    case limit.scan<-struct{}{}: limit.hits.Add(1);putBack=func(){<-limit.scan}
    case <-ctx.Done(): return ctx.Err()
    }
  }
  select{
  case r.sem<-struct{}{}:
  case <-ctx.Done(): putBack();return ctx.Err()
  }''')
x='''		<-r.sem
		if err == nil'''
assert r.count(x)==1
r=r.replace(x,'''  <-r.sem
  putBack()
  if err == nil''')
q.write_text(s[:a]+r+s[b:])
t=(p.parent/'ma1238/receipt_test.go').read_text().replace('ma1238','ma1244').replace('TestMA1238MixedScanPeer','TestMA1244OriginReserve')
j=t.index('type ma1244Delayer')
t=t[:j]+'''type ma1244Gate struct{urls map[string]bool;scan chan struct{};hits atomic.Int64}
var ma1244Limit atomic.Pointer[ma1244Gate]

'''+t[j:]
a=t.index(' for _,delay:=range ')
b=t.index('    base:=rs.http.Transport',a)
t=t[:a]+''' for _,lane:=range []struct{delay time.Duration; peers int}{{0,32},{3*time.Millisecond,32},{3*time.Millisecond,0}}{
  delay:=lane.delay
  t.Run(fmt.Sprintf("%s/%d",delay,lane.peers),func(t *testing.T){
   for pair:=range 5 {for j:=range 4{
    mode:=(pair+j)%4
    if mode==0{ma1231Mode.Store(0)}else{ma1231Mode.Store(2)}
    s,e=OpenStore(root);mustOK(t,e)
    rs,e:=remoteStoreFor(root);mustOK(t,e)
    ma1244Limit.Store(nil)
    if mode>1{
     urls:=map[string]bool{}
     for _,p:=range targets{
      b:=remoteBodyAt(p.path);if b==nil{t.Fatal("scan URL missing")}
      urls[rs.objectURL(b.side.Key,"")]=true
     }
     ma1244Limit.Store(&ma1244Gate{urls:urls,scan:make(chan struct{},remoteFanout-(mode-1))})
    }
'''+t[b:]
t=t.replace('make([]*http.Request,32)','make([]*http.Request,lane.peers)')
t=t.replace('if lat[0]==0||track.gets.Load()==0{t.Fatal("missing control")}','''if track.gets.Load()==0{t.Fatal("missing control")}
    mid,tail,end:=int64(0),int64(0),int64(0)
    if len(lat)>0{mid,tail,end=lat[15],lat[30],lat[31];if lat[0]==0{t.Fatal("missing signed peer")}}
    hits:=int64(0)
    if cap:=ma1244Limit.Load();cap!=nil{hits=cap.hits.Load();if len(cap.scan)!=0||hits==0{t.Fatal("reserve gate missed or leaked",hits)}}
    ma1244Limit.Store(nil)''')
t=t.replace('lat[15],lat[30],lat[31],scan.Nanoseconds()', 'mid,tail,end,scan.Nanoseconds(),hits').replace('settled=%d', 'settled=%d gate_hits=%d').replace('scan.Nanoseconds(),hits,last.Nanoseconds()', 'scan.Nanoseconds(),last.Nanoseconds(),hits')
(p/'src/ma1244_test.go').write_text(t)

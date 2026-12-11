from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1391/src/zeros3.go').read_text()
a='var lr473ClusterMetadata atomic.Bool'
assert s.count(a)==1
s=s.replace(a,a+'\nvar lr484Tile atomic.Int32')
a='type reachabilityResult struct {'
assert s.count(a)==1
s=s.replace(a,a+'\n lr484Bodies map[[32]byte][32]byte')
a='type liveSet struct {'
assert s.count(a)==1
s=s.replace(a,a+'\n lr484Bodies map[[32]byte][32]byte')
a='return &liveSet{chunks: r.tbl, manifests: r.manTbl}'
assert s.count(a)==1
s=s.replace(a,'return &liveSet{chunks:r.tbl,manifests:r.manTbl,lr484Bodies:r.lr484Bodies}')
a='res.ManifestSHA[st.uuid] = st.sha'
assert s.count(a)==1
s=s.replace(a,a+'''
                if lr484Tile.Load()>0&&!deep&&o.mark==nil&&st.scope==scopeCurrent&&!st.jr&&len(v.sums)==32{
                   if res.lr484Bodies==nil {res.lr484Bodies=make(map[[32]byte][32]byte)}
                   var body [32]byte
                   copy(body[:],v.sums)
                   res.lr484Bodies[st.sha]=body
                }''')
a='lr473Ranks map[[32]byte]uint32'
assert s.count(a)==1
s=s.replace(a,a+'\n lr484Bodies map[[32]byte][32]byte')
a='comp.lr473Ranks,comp.lr473Manifest=ranks,live.hasManifest'
assert s.count(a)==1
s=s.replace(a,a+'\n comp.lr484Bodies=live.lr484Bodies')
i=s.index('func (s *Store) stagePackWithin(')
a='batch=group'
assert s[i:].count(a)==1
j=s.index(a,i)
s=s[:j]+'''if width:=int(lr484Tile.Load());width>0&&len(comp.lr484Bodies)>0{
            group=lr484ApplyTiles(group,width,comp)
        }
        '''+s[j:]
i=s.index('func (s *Store) stagePackWithin(')
s=s[:i]+'''func lr484ApplyTiles(group []compactCandidate,width int,comp *packCompressor)[]compactCandidate{
  n:=0
  idx:=make(map[[32]byte]int,len(group))
  for i,c:=range group{
    idx[c.sum]=i
    if comp.lr473Ranks[c.sum]>0{n++}
  }
  seen:=make([]bool,len(group))
  out:=make([]compactCandidate,0,len(group))
  add:=func(i int){if !seen[i]{out=append(out,group[i]);seen[i]=true}}
  for i:=0;i<n;i+=width{
     end:=min(n,i+width)
     for j:=i;j<end;j++{add(j)}
     for j:=i;j<end;j++{
        if body,ok:=comp.lr484Bodies[group[j].sum];ok{
            if at,ok:=idx[body];ok&&at>=n&&!comp.lr473Manifest(body){add(at)}
        }
     }
  }
  for i:=range group{add(i)}
  return out
}

'''+s[i:]
(p/'src/zeros3.go').write_text(s)
t=(q/'lr481/src/lr481_point_get_test.go').read_text().replace('LR481','LR484').replace('RankedGET','ActualTiles')
t=t.replace('var store [2]*Store','var store [3]*Store').replace('var server [2]*httptest.Server','var server [3]*httptest.Server')
t=t.replace('for mode := range 2 {','var baseBytes int64\n for mode:=range 3{')
t=t.replace('lr473ClusterMetadata.Store(mode == 1)','lr473ClusterMetadata.Store(mode>0)\n lr484Tile.Store(0)\n if mode==2{lr484Tile.Store(4)}')
a='if report.PacksWritten == 0 {'
assert t.count(a)==1
t=t.replace(a,'lr484Tile.Store(0)\n'+a)
a='st := s.packSnap()'
assert t.count(a)==1
t=t.replace(a,a+'''
    var size int64
    for _,p:=range st.packs{size+=p.size}
    if mode==0{baseBytes=size}else if size!=baseBytes{t.Fatal("tile layout changed pack bytes",size,baseBytes)}
''')
t=t.replace('for slot := range 2 {','for slot := range 3 {').replace('mode := (pair + slot) % 2','mode := (pair + slot) % 3')
i=t.index('for _, seq := range')
t=t[:i]+'''defer ma1391ReadWindows.Store(false)
   ma1391ReadWindows.Store(true)
   var compare []byte
   for pair:=range 9{
      for slot:=range 3{
        mode:=(pair+slot)%3
        s,srv:=store[mode],server[mode]
        s.purgeReadCaches();s.fds.purge()
        a0,w0:=ma1391Accepted.Load(),ma1391Reads.Load()
        t0:=time.Now()
        r:=doSignedRequest(t,srv.Client(),srv.URL,signer,http.MethodGet,"/b?list-type=2&max-keys=1000",nil,nil)
        data,e:=io.ReadAll(r.Body);mustOK(t,e);mustOK(t,r.Body.Close())
        dt:=time.Since(t0)
        if r.StatusCode!=200{t.Fatal("LIST status",r.StatusCode)}
        if pair==0&&slot==0{compare=data}else if !bytes.Equal(compare,data){t.Fatal("LIST output changed")}
        t.Logf("LR484-list mode=%d pair=%d accept=%d windows=%d ns=%d",mode,pair,ma1391Accepted.Load()-a0,ma1391Reads.Load()-w0,dt.Nanoseconds())
      }
   }
   ma1391ReadWindows.Store(false)
   '''+t[i:]
(p/'src/lr484_actual_tiles_test.go').write_text(t)

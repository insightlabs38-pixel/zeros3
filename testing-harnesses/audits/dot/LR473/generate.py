from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'lr470/src/zeros3.go').read_text().replace('lr470','lr473')
a='lr473Manifest func([32]byte)bool'
assert s.count(a)==1
s=s.replace(a,a+'\n lr473Ranks map[[32]byte]uint32')
a='if comp!=nil&&lr473ClusterMetadata.Load(){comp.lr473Manifest=live.hasManifest}'
assert s.count(a)==1
s=s.replace(a,'''if comp!=nil&&lr473ClusterMetadata.Load(){
     ranks,err:=s.lr473CurrentRanks()
     if err!=nil{return nil,err}
     comp.lr473Ranks,comp.lr473Manifest=ranks,live.hasManifest
 }''')
a='var lr473ClusterMetadata atomic.Bool'
assert s.count(a)==1
s=s.replace(a,a+'''
func(s *Store)lr473CurrentRanks()(map[[32]byte]uint32,error){
 s.mu.Lock()
 view,release,e:=s.nsObjectView("")
 s.mu.Unlock()
 if e!=nil{return nil,e}
 defer release()
 ranks:=make(map[[32]byte]uint32)
 for view.next(){
   if len(ranks)>=32768{return nil,fmt.Errorf("LR473 fixture ranking cap exceeded")}
   x,e:=view.value();if e!=nil{return nil,e}
   if ranks[x.manifestSHA256]==0{ranks[x.manifestSHA256]=uint32(len(ranks)+1)}
 }
 return ranks,view.err
}
''')
a='for _,c:=range batch{if comp.lr473Manifest(c.sum){group=append(group,c)}}'
assert s.count(a)==1
s=s.replace(a,'''for _,c:=range batch{if comp.lr473Ranks[c.sum]>0{group=append(group,c)}}
        slices.SortFunc(group,func(a,b compactCandidate)int{return int(comp.lr473Ranks[a.sum])-int(comp.lr473Ranks[b.sum])})
        for _,c:=range batch{if comp.lr473Ranks[c.sum]==0&&comp.lr473Manifest(c.sum){group=append(group,c)}}''')
(p/'src/zeros3.go').write_text(s)
t=(q/'lr470/src/lr470_pack_locality_linux_test.go').read_text().replace('lr470','lr473').replace('LR470','LR473')
t=t.replace('"testing"','"testing"\n"runtime"\n"time"')
a='r, e := repackStore(dir, repackOptions'
i=t.index(a)
t=t[:i]+'''var allocA,allocB runtime.MemStats
                    runtime.ReadMemStats(&allocA)
                    start:=time.Now()
                    '''+t[i:]
a='if r.PacksWritten == 0 {'
assert t.count(a)==1
t=t.replace(a,'''dt:=time.Since(start)
                    runtime.ReadMemStats(&allocB)
                    t.Logf("LR473-repack shape=%s phase=%s ns=%d alloc=%d",shape,phase,dt.Nanoseconds(),allocB.TotalAlloc-allocA.TotalAlloc)
                    '''+a)
(p/'src/lr473_pack_locality_linux_test.go').write_text(t)

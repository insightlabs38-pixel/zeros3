from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'lr488/src/zeros3.go').read_text()
a='var lr488Parallel atomic.Bool'
assert s.count(a)==1
s=s.replace(a,a+'\nvar lr489StageNS atomic.Int64')
a='func (s *Store) stagePackWithin(t tier, batch []compactCandidate, read func([32]byte) ([]byte, error), skip func(compactCandidate, error) error, comp *packCompressor, stageBytes int64, checkpoint func() error, bodyHash *[32]byte) (string, []packEntry, error) {'
assert s.count(a)==1
s=s.replace(a,a+'''
 lr489Started:=time.Now()
 defer func(){lr489StageNS.Add(time.Since(lr489Started).Nanoseconds())}()
''')
(p/'src/zeros3.go').write_text(s)
t=(q/'lr488/src/lr488_parallel_tiles_test.go').read_text().replace('LR488','LR489').replace('ParallelTiles','WriterCost')
t=t.replace('for pair := range 4 {','for pair := range 6 {').replace('for slot := range 2 {','for slot := range 3 {').replace('mode := (pair + slot) % 2','mode := (pair + slot) % 3')
a='lr488Parallel.Store(mode == 1)'
assert t.count(a)==1
t=t.replace(a,'''lr473ClusterMetadata.Store(mode>0)
     lr488Parallel.Store(mode==2)
     lr485ByteTiles.Store(mode==2)
     lr484Tile.Store(0)
     if mode==2{lr484Tile.Store(4)}
     stage0:=lr489StageNS.Load()''')
a='var base []string'
assert t.count(a)==1
t=t.replace(a,'''type format struct{stored,logical uint32;codec byte}
      base:=map[[32]byte]format{}
      var baseBytes int64''')
a=t.index('pids := []string{}')
b=t.index('for i := 0; i < n; i += 19',a)
t=t[:a]+'''var bytesN int64
        for _,p:=range st.packSnap().packs{
           bytesN+=p.size
           _,entries,e:=loadPackFile(p.path);mustOK(t,e)
           for _,en:=range entries{
             f:=format{en.stored,en.logical,en.codec}
             if slot==0{base[en.sha]=f}else if old,ok:=base[en.sha];!ok||f!=old{t.Fatal("stored record encoding changed",en.sha,f,old)}
           }
        }
        if slot==0{baseBytes=bytesN}else if baseBytes!=bytesN{t.Fatal("physical pack size changed",bytesN,baseBytes)}
        '''+t[b:]
t=t.replace('"path/filepath"\n','').replace('"slices"\n','')
t=t.replace('ns=%d alloc=', 'ns=%d stage_ns=%d alloc=')
t=t.replace('dt.Nanoseconds(), b.TotalAlloc', 'dt.Nanoseconds(),lr489StageNS.Load()-stage0,b.TotalAlloc')
(p/'src/lr489_writer_cost_test.go').write_text(t)

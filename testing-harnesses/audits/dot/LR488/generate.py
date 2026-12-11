from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'lr487/src/zeros3.go').read_text()
a='var lr487ArenaMode atomic.Int32'
assert s.count(a)==1
s=s.replace(a,a+'\nvar lr488Parallel atomic.Bool')
a='if err:=lr485StageTiles(b,batch,read,comp,pause);err!=nil{b.Abort();return "",nil,err}'
assert s.count(a)==1
s=s.replace(a,'''var err error
        if workers:=maintWorkers();lr488Parallel.Load()&&workers>1&&len(batch)>=2*stageWindowRecords {
           err=s.lr488StageTiles(b,batch,read,comp,workers,pause)
        }else{err=lr485StageTiles(b,batch,read,comp,pause)}
        if err!=nil{b.Abort();return "",nil,err}''')
a='func (s *Store) stageRecordsParallel(b *packBuilder, batch []compactCandidate, read func([32]byte) ([]byte, error), skip func(compactCandidate, error) error, tmpl *packCompressor, workers int, pause func(int64) error) error {'
assert s.count(a)==1
s=s.replace(a,a+'''
 return s.lr488StageEmit(b,batch,read,skip,tmpl,workers,pause,nil)
}

func (s *Store) lr488StageEmit(b *packBuilder, batch []compactCandidate, read func([32]byte) ([]byte,error), skip func(compactCandidate,error)error, tmpl *packCompressor,workers int,pause func(int64)error,emit func(int,compactCandidate,stagedRecord)error) error {''')
a='b.addEncoded(c.sum, r.logical, r.payload, r.codec)'
i=s.index('func (s *Store) lr488StageEmit(')
assert s[i:].count(a)==1
s=s[:i]+s[i:].replace(a,'''if emit==nil{b.addEncoded(c.sum,r.logical,r.payload,r.codec)}else if err:=emit(w.lo+k,c,r);err!=nil{return err}''')
i=s.index('func (s *Store) stagePackWithin(')
s=s[:i]+(p/'writer.txt').read_text()+'\n'+s[i:]
(p/'src/zeros3.go').write_text(s)
t=(q/'lr487/src/lr487_tile_arena_test.go').read_text().replace('LR487','LR488').replace('TileArena','ParallelTiles')
t=t.replace('t.Setenv("ZEROS3_MAINT_WORKERS", "1")','t.Setenv("ZEROS3_MAINT_WORKERS", "2")')
t=t.replace('defer lr487ArenaMode.Store(0)','lr487ArenaMode.Store(2)\n defer lr487ArenaMode.Store(0)\n defer lr488Parallel.Store(false)')
t=t.replace('for slot := range 3 {','for slot := range 2 {').replace('mode := (pair + slot) % 3','mode := (pair + slot) % 2')
t=t.replace('lr487ArenaMode.Store(int32(mode))','lr488Parallel.Store(mode==1)')
(p/'src/lr488_parallel_tiles_test.go').write_text(t)

from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'lr484/src/zeros3.go').read_text()
a='var lr484Tile atomic.Int32'
assert s.count(a)==1
s=s.replace(a,a+'\nvar lr485ByteTiles atomic.Bool')
a='width>0&&len(comp.lr484Bodies)>0'
assert s.count(a)==1
s=s.replace(a,a+'&&!lr485ByteTiles.Load()')
a='if workers := maintWorkers(); workers > 1 && len(batch) >= 2*stageWindowRecords {'
assert s.count(a)==1
s=s.replace(a,'''if lr485ByteTiles.Load()&&comp!=nil&&t==tierHot&&len(comp.lr484Bodies)>0&&comp.blockLog==0{
        if err:=lr485StageTiles(b,batch,read,comp,pause);err!=nil{b.Abort();return "",nil,err}
    }else '''+a)
i=s.index('func (s *Store) stagePackWithin(')
s=s[:i]+(p/'writer.txt').read_text()+'\n'+s[i:]
(p/'src/zeros3.go').write_text(s)
t=(q/'lr484/src/lr484_actual_tiles_test.go').read_text().replace('LR484','LR485').replace('ActualTiles','ActualByteTiles')
t=t.replace('t.Setenv("ZEROS3_MAINT_WORKERS", "2")','t.Setenv("ZEROS3_MAINT_WORKERS", "1")')
a='lr484Tile.Store(4)'
assert t.count(a)==1
t=t.replace(a,a+'\n lr485ByteTiles.Store(true)')
a='lr484Tile.Store(0)\n\t\tif report.PacksWritten'
assert t.count(a)==1
t=t.replace(a,'lr484Tile.Store(0)\n lr485ByteTiles.Store(false)\n\t\tif report.PacksWritten')
a='report, e := repackStore(dir, repackOptions'
i=t.index(a)
t=t[:i]+'''startWrite:=time.Now()
   var wa,wb runtime.MemStats
   runtime.ReadMemStats(&wa)
   '''+t[i:]
a='lr485ByteTiles.Store(false)'
assert t.count(a)==1
t=t.replace(a,'''lr485ByteTiles.Store(false)
        writeElapsed:=time.Since(startWrite)
        runtime.ReadMemStats(&wb)
        t.Logf("LR485-write mode=%d ns=%d alloc=%d",mode,writeElapsed.Nanoseconds(),wb.TotalAlloc-wa.TotalAlloc)''')
a='var baseBytes int64'
assert t.count(a)==1
t=t.replace(a,a+'''
   type fingerprint struct{ stored,logical uint32; codec byte }
   baseRecords:=map[[32]byte]fingerprint{}
''')
a='for _, p := range st.packs {\n\t\t\tsize += p.size\n\t\t}'
assert t.count(a)==1
t=t.replace(a,'''for _,p:=range st.packs{
      size+=p.size
      _,entries,e:=loadPackFile(p.path);mustOK(t,e)
      for _,entry:=range entries{
        z:=fingerprint{entry.stored,entry.logical,entry.codec}
        if mode==0{baseRecords[entry.sha]=z}else if baseRecords[entry.sha]!=z{
           t.Fatal("layout changed per-digest physical codec or length",entry.sha,z,baseRecords[entry.sha])
        }
      }
    }''')
(p/'src/lr485_actual_byte_tiles_test.go').write_text(t)

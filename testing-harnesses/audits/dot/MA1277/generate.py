from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1269/src/zeros3.go').read_text().replace('ma1269','ma1277')
def block(src):
 a=src.index('func buildRemoteReadIndex(')
 b=src.index('// parseRemoteReadIndex',a)
 return src[a:b]
stock=block((p.parent/'recovery-df6970/src/zeros3.go').read_text())
assert block(s)==stock
qualified=block((p.parent/'ma1226/src/zeros3.go').read_text())
assert 'maxRaw' in qualified and 'tbl := data[start:]' in qualified
s=s.replace(stock,qualified,1)
target=p/'src/zeros3.go'
a='\tma1277Times[0] = time.Since(ma1277Start).Nanoseconds()'
assert s.count(a)==1
s=s.replace(a,'''
 type indexResult struct{data []byte; err error; ns int64}
 var future chan indexResult
 build := func(at io.ReaderAt, n int64, id string, off int64) indexResult {
   begin := time.Now()
   b, e := buildRemoteReadIndex(at,n,id,off)
   return indexResult{b,e,time.Since(begin).Nanoseconds()}
 }
 if prepared!=nil && ma1277Mode==2 {
   view:=bytes.NewReader(prepared)
   n,id,offset:=size,g[0].info.id,members[0].Offset
   future=make(chan indexResult,1)
   go func(){future<-build(view,n,id,offset)}()
   defer func(){if future!=nil{<-future}}()
 }
'''+a)
a='ri, err := buildRemoteReadIndex(files[i], m.info.size, m.info.id, members[i].Offset)'
assert s.count(a)==1
s=s.replace(a,'''var idx indexResult
  wait := time.Now()
  switch {
  case future!=nil:
    idx=<-future;future=nil
  case prepared!=nil && ma1277Mode==1:
    idx=build(bytes.NewReader(prepared),m.info.size,m.info.id,members[i].Offset)
  default:
    idx=build(ma1277IndexAt{files[i]},m.info.size,m.info.id,members[i].Offset)
  }
  ma1277IndexNS=idx.ns
  ma1277WaitNS=time.Since(wait).Nanoseconds()
  ri,err:=idx.data,idx.err''')
target.write_text(s)
t=(p.parent/'ma1269/src/ma1269_test.go').read_text().replace('ma1269','ma1277').replace('MA1269','MA1277')
a='var ma1277Start time.Time'
t=t.replace(a,a+'''
var ma1277Mode int
var ma1277IndexNS, ma1277WaitNS int64
var ma1277IndexFile atomic.Int64
type ma1277IndexAt struct{io.ReaderAt}
func(a ma1277IndexAt)ReadAt(p []byte,off int64)(int,error){n,e:=a.ReaderAt.ReadAt(p,off);ma1277IndexFile.Add(int64(n));return n,e}
''')
t=t.replace('OffloadPhaseBreakdown','OffloadIndexOverlap')
a='{"single-small", 1, 950 << 10}, {"single-wide", 1, 15 << 20}, {"single-wide-delayed", 1, 15 << 20}, {"bundle", 2, 1250 << 10}, {"multi", 1, 19 << 20},'
assert t.count(a)==1
t=t.replace(a,'{"single-small", 1, 950 << 10}, {"single-wide", 1, 15 << 20}, {"single-wide-delayed", 1, 15 << 20},')
t=t.replace('pair := range 4','pair := range 6').replace('arm := range 2','arm := range 3').replace('(pair + arm) % 2','(pair + arm) % 3')
t=t.replace('ma1277Enabled.Store(mode == 1)','ma1277Enabled.Store(true);ma1277Mode=mode;ma1277IndexNS=0;ma1277WaitNS=0;ma1277IndexFile.Store(0)')
a=t.index('expected := q.PackBytes * 2')
b=t.index('front, signer',a)
t=t[:a]+'''expected := q.PackBytes
    if q.Packs!=1 || q.Bundles!=0 || q.Objects!=1 || q.Remote.Puts!=1 || q.VerifyBytes!=q.ObjectBytes || source!=expected {
      t.Fatal("single pack/source proof mismatch",q,source,expected)
    }
    indexFile:=ma1277IndexFile.Load()
    if (indexFile>0)!=(mode==0) || ma1277IndexNS<=0 {t.Fatal("index phase mismatch",mode,indexFile,ma1277IndexNS)}
    for _,pack:=range s.packSnap().packs {
      if pack.tier==tierCold {
        side,e:=readRemoteSidecar(remoteSidecarPath(pack.path));mustOK(t,e)
        if side.ReadIndexBytes<=0 || side.ReadIndexSHA256==""{t.Fatal("missing verified sidecar")}
      }
    }
    '''+t[b:]
t=t.replace('publish=%d",','publish=%d index=%d index_wait=%d index_file=%d",')
t=t.replace('elapsed.Nanoseconds()-ma1277Times[2])','elapsed.Nanoseconds()-ma1277Times[2],ma1277IndexNS,ma1277WaitNS,indexFile)')
assert 'index_wait=%d' in t and 'indexFile)' in t
(p/'src/ma1277_test.go').write_text(t)

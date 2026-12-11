from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1281/src/zeros3.go').read_text()
i=s.index('func (s *Store) offloadObject(')
j=s.index('func writeRemoteStub(',i)
part=s[i:j]
a='fireTestHook(hookRemoteBeforeUpload)'
assert part.count(a)==1
part=part.replace(a,'''var earlyView []byte
 var earlyBody [32]byte
 earlyReady:=prepared!=nil && ma1286Enabled.Load()
 if earlyReady {
  var e error
  earlyView,e=prepared.readIndex(g[0].info.id,members[0].Offset)
  if e!=nil{return size,0,0,e}
  earlyBody=prepared.body
 }
 ma1286Times[0]=time.Since(ma1286Start).Nanoseconds()
 '''+a)
a='fireTestHook(hookRemoteAfterUpload)'
assert part.count(a)==1
part=part.replace(a,'''if earlyReady {prepared=nil}
 ma1286Times[1]=time.Since(ma1286Start).Nanoseconds()
 ma1286HeapAfterPut()
 '''+a)
a='fireTestHook(hookRemoteVerified)'
assert part.count(a)==1
part=part.replace(a,'''ma1286Times[2]=time.Since(ma1286Start).Nanoseconds()
 '''+a)
a='''var ri []byte
		if prepared != nil {'''
assert part.count(a)==1
part=part.replace(a,'''var ri []byte
        if earlyReady {
          if id.bodySHA!=earlyBody{return size,size,stubs,fmt.Errorf("remote: original pack %s identity differs from the upload snapshot",m.info.id)}
          ri=earlyView
        }else if prepared != nil {''')
a='io.NewSectionReader(f, 0, m.info.size)'
assert part.count(a)==1
part=part.replace(a,'io.NewSectionReader(ma1286At{ReaderAt:f},0,m.info.size)')
s=s[:i]+part+s[j:]
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1269/src/ma1269_test.go').read_text().replace('ma1269','ma1286').replace('MA1269','MA1286').replace('OffloadPhaseBreakdown','PostUploadSnapshotLifetime')
a='var ma1286Start time.Time'
t=t.replace(a,a+'''
var ma1286PostHeap uint64
func ma1286HeapAfterPut(){
   runtime.GC(); runtime.GC()
   var m runtime.MemStats
   runtime.ReadMemStats(&m)
   ma1286PostHeap=m.HeapAlloc
}
''')
t=t.replace('{"single-small", 1, 950 << 10}, {"single-wide", 1, 15 << 20}, {"single-wide-delayed", 1, 15 << 20}, {"bundle", 2, 1250 << 10}, {"multi", 1, 19 << 20},','{"single-small",1,950<<10},{"single-wide",1,15<<20},')
a='''expected := q.PackBytes * 2
						single := strings.HasPrefix(lane.name, "single-")
						if single && mode == 1 {
							expected = q.PackBytes
						}'''
assert t.count(a)==1
t=t.replace(a,'expected:=q.PackBytes').replace('\n\t"strings"','\n\t"strings"')
t=t.replace('runtime.GC()\n\t\t\t\t\t\tvar x','runtime.GC();runtime.GC()\n\t\t\t\t\t\tvar x')
t=t.replace('publish=%d",','publish=%d heap_base=%d heap_post_put=%d heap_delta=%d",')
t=t.replace('elapsed.Nanoseconds()-ma1286Times[2])','elapsed.Nanoseconds()-ma1286Times[2],x.HeapAlloc,ma1286PostHeap,int64(ma1286PostHeap)-int64(x.HeapAlloc))')
assert 'heap_delta=%d' in t
(p/'src/ma1286_test.go').write_text(t)

from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1388/src/zeros3.go').read_text()
a='var ma1388ReadScratch atomic.Bool'
assert s.count(a)==1
s=s.replace(a,'''var ma1390ScratchMode atomic.Int32
'''+a)
a='func (s *Store) listManifestScratchUseful('
i=s.index(a)
s=s[:i]+'''func (s *Store) ma1390WarmSample(page listObjectsV2Page)bool {
 if len(page.contents)<256{return false}
 for i:=range 8 {
  obj:=page.contents[i*len(page.contents)/8].entry
  if s.mcache.peek(obj.manifestSHA256,obj.manifestUUID)==nil{return false}
 }
 return true
}
'''+s[i:]
a='''	var listScratch []byte
	if groupedTimes == nil && ma1388ReadScratch.Load() && srv.store.listManifestScratchUseful(page) {
		listScratch = make([]byte, 4096)
	}'''
assert s.count(a)==1
s=s.replace(a,'''var listScratch []byte
    mode:=ma1390ScratchMode.Load()
    useScratch:=groupedTimes==nil&&ma1388ReadScratch.Load()&&
       (mode!=1||!srv.store.ma1390WarmSample(page))&&srv.store.listManifestScratchUseful(page)
    if useScratch&&mode!=2 {listScratch=make([]byte,4096)}''')
assert s.count('if listScratch != nil {')==1
s=s.replace('if listScratch != nil {','if useScratch {').replace('obj.entry, h, listScratch)','obj.entry, h, &listScratch)')
a='manifestCreatedAtScratch(obj *objectEntry, h *packHandles, scratch []byte)'
assert s.count(a)==1
s=s.replace(a,'manifestCreatedAtScratch(obj *objectEntry, h *packHandles, scratch *[]byte)')
a='''if ok && len(scratch) >= 4096 && !s.chunkRetired(obj.manifestSHA256) {
		in := scratch
		var out []byte
		if split > 0 {
			in, out = scratch[:split:split], scratch[split:]
		}'''
assert s.count(a)==1
s=s.replace(a,'''if ok && !s.chunkRetired(obj.manifestSHA256) {
        if len(*scratch)<4096{*scratch=make([]byte,4096)}
		in := *scratch
		var out []byte
		if split > 0 {
			in, out = in[:split:split], in[split:]
		}''')
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1388/src/ma1388_mixed_list_test.go').read_text().replace('MA1388','MA1390').replace('TestMA1390CombinedLoad','TestMA1390WarmManifest')
a=t.index('\n\t\t\tfor _, warm := range')
b=t.rindex('\n\t\t})')
t=t[:a]+'''
            ma1388ReadScratch.Store(true)
            ma1376XMLMode.Store(2)
            defer ma1390ScratchMode.Store(0)
            for _,pct:=range []int{0,50,90,100,-1}{
              s.purgeReadCaches()
              cached:=0
              for i,row:=range page.contents{
                selected:=(i*7919+107)%1000<pct*10
                if pct==-1 {selected=i%(len(page.contents)/8)==0}
                if selected {
                    _,_,e=s.HeadObject("b",row.key)
                    mustOK(t,e)
                    cached++
                }
              }
              visited:=0
              for _,row:=range page.contents{
                  if s.mcache.peek(row.entry.manifestSHA256,row.entry.manifestUUID)!=nil{visited++}
              }
              if visited!=cached{t.Fatal("cache mask did not fit",cached,visited)}
              sample:=s.ma1390WarmSample(page)
              t.Logf("MA1390-warm lane=%s pct=%d cached=%d sample=%t",shape,pct,cached,sample)
              for pair:=range 7{for slot:=range 3{
                mode:=(pair+slot)%3
                ma1390ScratchMode.Store(int32(mode))
                if read()!=want{t.Fatal("warm-up differs")}
                s.fds.purge()
                var a,b runtime.MemStats
                runtime.ReadMemStats(&a)
                t0:=time.Now();got:=read();dt:=time.Since(t0)
                runtime.ReadMemStats(&b)
                if got!=want{t.Fatal("signed LIST differs")}
                t.Logf("MA1390 lane=%s pct=%d mode=%d pair=%d ns=%d alloc=%d",shape,pct,mode,pair,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
              }}
            }'''+t[b:]
(p/'src/ma1390_warm_manifest_test.go').write_text(t)

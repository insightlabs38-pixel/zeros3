from pathlib import Path
p=Path(__file__).resolve().parent
e=p/'src/zeros3.go'
s=e.read_text()
a=s.index('func (s *Store) remoteOffload(opt RemoteOffloadOptions)')
z=s.index('// errOffloadShared',a)
f=s[a:z]
x='rr, err := s.computeReachabilityObserved(false, func(scope rootScope, bucket, key string, chunks []chunkRef) {'
assert f.count(x)==1
f=f.replace(x,'''observe:=s.computeReachabilityObserved
 mode:=ma1239Mode.Load()
 if mode!=0{observe=s.reachabilityScan}
 rr, err := observe(false, func(scope rootScope, bucket, key string, chunks []chunkRef) {''')
x='''metadata := map[string]bool{}
	for _, u := range s.packUsages(rr.live()) {
		if u.LiveManifestRecords > 0 {
			metadata[u.ID] = true
		}
	}'''
assert f.count(x)==1
f=f.replace(x,'''metadata := ma1239ManifestPacks(s, &rr, mode)''')
insert='''func ma1239ManifestPacks(s *Store,rr *reachabilityResult,mode int64) map[string]bool{
 metadata:=make(map[string]bool)
 if mode==2&&rr.manTbl!=nil{
   st:=s.packSnap()
   for _,sum:=range rr.manTbl.keys{
    loc,ok:=st.lookup(sum)
    if !ok || st.packs[loc.pack].open || st.isGone(uint32(loc.pack)) ||
       loc.codec==packCodecDict || loc.codec==packCodecNativeDict{continue}
    metadata[st.packs[loc.pack].id]=true
   }
   return metadata
 }
 var usages []packUsage
 if mode!=0{usages=s.packUsagesLive(rr.liveSet())}else{usages=s.packUsages(rr.live())}
 for _,u:=range usages{if u.LiveManifestRecords>0{metadata[u.ID]=true}}
 return metadata
}

'''
e.write_text(s[:a]+insert+f+s[z:])
t=(p.parent/'ma1185/receipt_test.go').read_text().replace('ma1185','ma1239').replace('MA1185GroupedRootObservation','MA1239OldAndDirectMetadata')
t=t.replace('"slices";','')
t=t.replace('var ma1239On atomic.Bool','var ma1239Mode atomic.Int64')
a=t.index('   type entry struct')
b=t.index('   opt:=DefaultRemoteOffloadOptions()',a)
t=t[:a]+'''   rr,e:=s.computeReachability(false);mustOK(t,e)
   if !rr.OK(){t.Fatal(rr.Issues)}
   metadata:=ma1239ManifestPacks(s,&rr,0)
   if len(metadata)==0{t.Fatal("metadata control not exercised")}
   for _,mode:=range []int64{1,2}{
    if wanted:=ma1239ManifestPacks(s,&rr,mode);!reflect.DeepEqual(metadata,wanted){t.Fatal("metadata pack set changed",mode,metadata,wanted)}
   }
   t.Logf("fixture=%d metadata=%d manifests=%d chunks=%d",n,len(metadata),rr.manTbl.len(),rr.tbl.len())
'''+t[b:]
t=t.replace('ma1239On.Store(false)','ma1239Mode.Store(0)').replace('ma1239On.Store(true)','ma1239Mode.Store(2)')
t=t.replace('for pair:=0;pair<4;pair++{','for pair:=0;pair<5;pair++{')
t=t.replace('for _,on:=range []bool{pair%2==1,pair%2==0}{\n      ma1239On.Store(on);runtime.GC()', 'for j:=range 3{\n      mode:=(pair+j)%3;ma1239Mode.Store(int64(mode));runtime.GC()')
t=t.replace('variant=%v','mode=%d').replace(',n,pair,on,cpu',',n,pair,mode,cpu')
t=t.replace('if report.Packs!=p.Packs||report.VerifyBytes!=report.ObjectBytes','if report.Packs!=p.Packs||report.KeptMetadata!=p.KeptMetadata||report.VerifyBytes!=report.ObjectBytes')
(p/'src/ma1239_test.go').write_text(t)

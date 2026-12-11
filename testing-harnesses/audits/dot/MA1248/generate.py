from pathlib import Path
p=Path(__file__).resolve().parent
q=p/'src/zeros3.go'
s=q.read_text()
a=s.index('func (s *Store) remoteOffload(opt RemoteOffloadOptions)')
b=s.index('// errOffloadShared',a)
body=s[a:b]
old='''metadata := map[string]bool{}
	for _, u := range s.packUsagesLive(rr.liveSet()) {
		if u.LiveManifestRecords > 0 {
			metadata[u.ID] = true
		}
	}'''
assert body.count(old)==1
body=body.replace(old,'metadata := remoteOffloadManifestPacks(s.packSnap(), &rr)')
marker='// remoteOffload uploads the selected local cold packs'
i=s.index(marker)
helper='''// sparseOffloadManifests bounds point lookups on the file-backed locator.
func sparseOffloadManifests(rr *reachabilityResult) bool {
 if rr.tbl == nil || rr.manTbl == nil || rr.graphLive != nil {
  return false
 }
 n := rr.manTbl.len()
 return n <= 4096 && n <= rr.tbl.len()/16
}

// remoteOffloadManifestPacks preserves primary-location eligibility while
// avoiding a whole locator walk when the binary manifest roster is sparse.
func remoteOffloadManifestPacks(st *packState, rr *reachabilityResult) map[string]bool {
 metadata := map[string]bool{}
 if sparseOffloadManifests(rr) {
  for _, sum := range rr.manTbl.keys {
   loc, ok := st.lookup(sum)
   if !ok || st.packs[loc.pack].open || st.isGone(uint32(loc.pack)) ||
      loc.codec == packCodecDict || loc.codec == packCodecNativeDict {
    continue
   }
   metadata[st.packs[loc.pack].id] = true
  }
  return metadata
 }
 for _, u := range packUsagesForState(st, rr.liveSet()) {
  if u.LiveManifestRecords > 0 {
   metadata[u.ID] = true
  }
 }
 return metadata
}

'''
q.write_text(s[:i]+helper+s[i:a]+body+s[b:])
t=(p.parent/'ma1245/receipt_test.go').read_text().replace('MA1245StoredMetadataHoldout','MA1248GuardedMetadataHoldout').replace('ma1245','ma1248')
t=t.replace(' "runtime"\n','').replace(' "sync/atomic"\n','').replace('var ma1239Mode atomic.Int64\n','')
a=t.index('  metadata:=ma1239ManifestPacks')
b=t.index('  opt:=DefaultRemoteOffloadOptions()',a)
t=t[:a]+'''  if sparseOffloadManifests(&rr)==dense{t.Fatal("sparse/dense branch wrong",dense,rr.manTbl.len(),rr.tbl.len())}
  metadata:=map[string]bool{}
  for _,u:=range packUsagesForState(s.packSnap(),rr.liveSet()){if u.LiveManifestRecords>0{metadata[u.ID]=true}}
  if len(metadata)==0 || !maps.Equal(metadata,remoteOffloadManifestPacks(s.packSnap(),&rr)){t.Fatal("metadata set mismatch",len(metadata))}
  t.Logf("dense=%t physical_runs=%d records=%d manifests=%d chunks=%d kept=%d",dense,ls.Runs,ls.RunRows,rr.manTbl.len(),rr.tbl.len(),len(metadata))
'''+t[b:]
t=t.replace('  ma1239Mode.Store(1)\n','')
a=t.index('  for pair:=range 5')
b=t.index('opt.Apply=true',a)
t=t[:a]+'''  repeat,e:=s.remoteOffload(opt);mustOK(t,e)
  rep,e:=json.Marshal(repeat);mustOK(t,e)
  if !bytes.Equal(b,rep){t.Fatal("complete dry plan unstable")}
  '''+t[b:]
pos=t.index('func TestMA1248GuardedMetadataHoldout')
t=t[:pos]+'''func TestMA1248SparseGuardBounds(t *testing.T){
 for _,x:=range []struct{man,chunk int;want bool}{{0,0,true},{32,511,false},{32,512,true},{4096,65536,true},{4097,65552,false}}{
  r:=reachabilityResult{tbl:&digestTable{keys:make([][32]byte,x.chunk)},manTbl:&digestTable{keys:make([][32]byte,x.man)}}
  if sparseOffloadManifests(&r)!=x.want{t.Fatal("guard mismatch",x)}
 }
 if sparseOffloadManifests(&reachabilityResult{}){t.Fatal("legacy input should use the full walk")}
 r:=reachabilityResult{tbl:&digestTable{},manTbl:&digestTable{},graphLive:&liveSet{}}
 if sparseOffloadManifests(&r){t.Fatal("incremental input should use the full walk")}
}
'''+t[pos:]
(p/'src/ma1248_test.go').write_text(t)

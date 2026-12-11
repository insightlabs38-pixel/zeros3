from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1364/src/zeros3.go').read_text().replace('ma1364','ma1365')
a='if ma1365Enabled.Load() && len(page.contents)>=256{scratch=make([]byte,4096)}'
assert s.count(a)==1
s=s.replace(a,'if ma1365Enabled.Load() && srv.store.ma1365ScratchUseful(page){scratch=make([]byte,4096)}')
a='func(s *Store)ma1365ScratchManifestTime'
assert a in s
h='''// Probe page geometry only; individual records are still verified.
func(s *Store)ma1365ScratchUseful(page listObjectsV2Page)bool{
 if len(page.contents)<256{return false}
 st:=s.packSnap()
 if len(st.packs)==0{return false}
 hits:=0
 const sample=8
 for i:=range sample{
  obj:=page.contents[i*len(page.contents)/sample].entry
  loc,ok:=st.lookup(obj.manifestSHA256)
  if ok&&loc.tier==tierHot&&loc.codec==packCodecRaw&&int64(loc.stored)+packRecHdr(st.packs[loc.pack].v2)<=4096{hits++}
 }
 return hits>=6
}
'''
(p/'src/zeros3.go').write_text(s.replace(a,h+a))
t=(q/'ma1364/src/ma1364_signed_list_linux_test.go').read_text().replace('ma1364','ma1365').replace('MA1364','MA1365').replace('SignedManifestScratch','GatedManifestScratch')
a='{"compressed", 1200, true, false}'
assert a in t
t=t.replace(a,a+', {"mixed-compression",1200,true,false}')
a='if lane.compressed {\n\t\t\t\t\tmeta ='
assert t.count(a)==1
t=t.replace(a,'if lane.compressed && (lane.name!="mixed-compression"||i%2==0) {\n\t\t\t\t\tmeta =')
a='if (lane.loose || lane.compressed) && ma1365Fallback.Load() == 0 {\n\t\t\t\t\t\t\tt.Fatal("fallback not exercised")\n\t\t\t\t\t\t}'
assert t.count(a)==1
t=t.replace(a,'''if (lane.loose||lane.compressed)&&(ma1365RawHit.Load()!=0||ma1365Fallback.Load()!=0) {
       t.Fatal("nonraw-majority page should skip the entire scratch path",lane.name,ma1365RawHit.Load(),ma1365Fallback.Load())
     }''')
(p/'src/ma1365_signed_list_linux_test.go').write_text(t)

from pathlib import Path
p=Path(__file__).resolve().parent
e=p/'src/zeros3.go'
s=e.read_text()
a=s.index('func (s *Store) remoteOffload(opt RemoteOffloadOptions)')
b=s.index('// errOffloadShared',a)
f=s[a:b]
for old,new in [('s.computeReachabilityObserved(false,', 's.reachabilityScan(false,'),
                ('s.packUsages(rr.live())','s.packUsagesLive(rr.liveSet())')]:
 assert f.count(old)==1,old
 f=f.replace(old,new,1)
e.write_text(s[:a]+f+s[b:])
src=(p.parent/'ma1239/src/ma1239_test.go').read_text().replace('ma1239','ma1242').replace('MA1239OldAndDirectMetadata','MA1242BinaryOffloadProof')
src=src.replace('"runtime"\n','').replace('"sync/atomic"\n','').replace('"syscall"\n','')
a=src.index('var ma1242Mode')
b=src.index('func TestMA1242BinaryOffloadProof',a)
src=src[:a]+'''func ma1242ManifestSet(us []packUsage)map[string]bool{
 m:=map[string]bool{}
 for _,u:=range us{if u.LiveManifestRecords>0{m[u.ID]=true}}
 return m
}
'''+src[b:]
a=src.index('metadata := ma1242ManifestPacks')
b=src.index('opt.Apply = true',a)
src=src[:a]+'''metadata:=ma1242ManifestSet(s.packUsages(rr.live()))
      if len(metadata)==0{t.Fatal("metadata control not exercised")}
      if got:=ma1242ManifestSet(s.packUsagesLive(rr.liveSet())); !reflect.DeepEqual(metadata,got) {
       t.Fatal("eligibility differs",metadata,got)
      }
      opt:=DefaultRemoteOffloadOptions()
      opt.Apply=false
      opt.BundleBelow=0
      p,e:=s.remoteOffload(opt);mustOK(t,e)
      want,e:=json.Marshal(p);mustOK(t,e)
      if p.Packs<2||p.KeptMetadata!=len(metadata){t.Fatal("dry plan control",p,len(metadata))}
      repeat,e:=s.remoteOffload(opt);mustOK(t,e)
      repeated,e:=json.Marshal(repeat);mustOK(t,e)
      if !bytes.Equal(want,repeated){t.Fatal("dry plan not stable")}
'''+src[b:]
pos='audit, e := s.Verify(true)'
j=src.index(pos)
src=src[:j]+'''for _,name:=range []string{"small-0000",fmt.Sprintf("small-%04d",n-1)}{
   r:=doSignedRequest(t,front.Client(),front.URL,signer,"GET","/b/"+name,nil,nil)
   got,err:=io.ReadAll(r.Body);r.Body.Close();mustOK(t,err)
   var i int;_,err=fmt.Sscanf(name,"small-%d",&i);mustOK(t,err)
   if r.StatusCode!=200||!bytes.Equal(got,genRandomBytes(int64(118300+i),(3+i%11)<<10)){t.Fatal("retained inline differs",name)}
 }
 t.Logf("roots=%d exact_remote_signed=6 exact_inline_signed=2 kept_metadata=%d remote_packs=%d",n,report.KeptMetadata,report.Packs)
'''+src[j:]
(p/'src/ma1242_test.go').write_text(src)

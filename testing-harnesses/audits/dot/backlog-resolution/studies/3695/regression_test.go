package main
import("bytes";"crypto/sha256";"fmt";"os";"reflect";"slices";"testing";"time")
func TestBacklogTierMoveSourceSnapshot3695(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 data,e:=os.ReadFile("/tmp/zs-base235/zeros3.go");must(e)
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 var ids []string;payloads:=map[string][]byte{};seen:=map[[32]byte]bool{}
 for at:=0;at+4096<=len(data)&&len(ids)<1024;at+=4096{
  body:=data[at:at+4096];sum:=sha256.Sum256(body);if seen[sum]{continue};seen[sum]=true
  b,e:=s.newPackBuilder(tierHot,nil,1);must(e);b.Add(sum,body);p,entries,e:=b.Finish();must(e);info,e:=s.publishPackExact(tierHot,p,entries,&b.sum);must(e);ids=append(ids,info.id);payloads[info.id]=body
 }
 if len(ids)!=1024{t.Fatal("actual unique packs",len(ids))}
 s.sealSegments();must(s.reloadPacks());snap:=s.packSnap()
 indexed:=map[string]packInfo{}
 for _,p:=range snap.packs{if p.tier==tierHot{indexed[p.id]=p}}
 if len(indexed)<len(ids){t.Fatal("pack inventory",len(indexed))}
 for _,n:=range []int{1,32,128,512,1024}{
  selected:=slices.Clone(ids[:n]);slices.Reverse(selected);selected=append(selected,selected[0])
  var totalA,totalB time.Duration
  for trial:=0;trial<5;trial++{
   var a,b []TierMoveItem;var ea,eb error
   opt:=func()tierMoveOptions{return tierMoveOptions{From:tierHot,To:tierWarm,IDs:slices.Clone(selected)}}
   arm:=func(stock bool){start:=time.Now();if stock{a,ea=s.planTierMove(opt());totalA+=time.Since(start)}else{b,eb=s.planTierMoveIndex3695(opt());totalB+=time.Since(start)}}
   if trial%2==0{arm(true);arm(false)}else{arm(false);arm(true)}
   if fmt.Sprint(ea)!=fmt.Sprint(eb)||!reflect.DeepEqual(a,b)||ea!=nil||len(a)!=n{t.Fatal("exact plan",n,ea,eb)}
  }
  t.Logf("actual 1024 native packs selected=%d five paired stock=%s indexed=%s",n,totalA,totalB)
 }
 for _,opt:=range []tierMoveOptions{{From:tierHot,To:tierWarm,All:true},{From:tierHot,To:tierHot,All:true},{From:tierHot,To:tierWarm,IDs:[]string{"invalid-id"}},{From:tierHot,To:tierWarm,IDs:[]string{fmt.Sprintf("%064x",1)}}}{
  a,ea:=s.planTierMove(opt);b,eb:=s.planTierMoveIndex3695(opt);if fmt.Sprint(ea)!=fmt.Sprint(eb)||!reflect.DeepEqual(a,b){t.Fatal("plan/error equivalence",opt,ea,eb)}
 }
 // Actual native move workflow, retaining exact captured descriptors under an owned
 // exclusive test fixture, not replacing copying, record proof, or publication.
 var lookupA,lookupB,moveTime time.Duration;var scanRows int
 for _,id:=range ids[:128]{
  st:=s.packSnap();start:=time.Now();var cur *packInfo
  for i:=range st.packs{scanRows++;p:=&st.packs[i];if p.id==id&&p.tier==tierHot{cur=p}}
  lookupA+=time.Since(start);start=time.Now();candidate,ok:=indexed[id];lookupB+=time.Since(start)
  if !ok||cur==nil||cur.id!=candidate.id||cur.path!=candidate.path||cur.records!=candidate.records||cur.size!=candidate.size{t.Fatal("source snapshot mismatch",id)}
  start=time.Now();must(s.movePack(id,tierHot,tierWarm));moveTime+=time.Since(start)
  dst:=filepathFor3695(s.root,tierWarm,id)
  info,entries,e:=verifyPackFile(dst);must(e);must(checkPackRecords(dst))
  if info.id!=id||len(entries)!=1||entries[0].sha!=sha256.Sum256(payloads[id]){t.Fatal("physical proof",id)}
  if _,e=os.Stat(candidate.path);!os.IsNotExist(e){t.Fatal("source not retired",e)}
 }
 must(s.reloadPacks());for _,id:=range ids[:128]{
  a,e:=s.planTierMove(tierMoveOptions{From:tierHot,To:tierWarm,IDs:[]string{id}});must(e);if len(a)!=1||a[0].Action!="already-moved"{t.Fatal("replayed action",id,a)}
  b,e:=s.planTierMoveIndex3695(tierMoveOptions{From:tierHot,To:tierWarm,IDs:[]string{id}});must(e);if !reflect.DeepEqual(a,b){t.Fatal("replay exact")}
 }
 // Actual source bytes survive all selected moves (native verified record reader).
 for _,id:=range ids[:128]{p:=filepathFor3695(s.root,tierWarm,id);raw,e:=os.ReadFile(p);must(e);if !bytes.Contains(raw,payloads[id]){t.Fatal("raw source body",id)}}
 t.Logf("actual 128 tier moves verified; source lookup scan rows=%d elapsed=%s captured-map=%s actual move=%s, lookup-only proportion=%.4f",scanRows,lookupA,lookupB,moveTime,float64(lookupA)/float64(moveTime))
}
func filepathFor3695(root string,t tier,id string)string{return tierPackDir(root,t)+string(os.PathSeparator)+id+packFileSuffix}

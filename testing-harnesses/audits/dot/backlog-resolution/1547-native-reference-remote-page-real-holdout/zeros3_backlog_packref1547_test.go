package main

import("bytes";"container/list";"crypto/sha256";"encoding/binary";"encoding/json";"encoding/hex";"fmt";"math/bits";"os";"slices";"testing")
type refCost1542 struct{rows,requests,rawPages,codePages,neededUnits,allUnits,wholeBytes int64; selectedBytes,selectedCalls [3]int64; anchorBytes,programBytes int64}
type refRange1542 struct{lo,hi int}
func pageCost1542(t *testing.T, e packEntry, raw,anchor []byte,mask uint64,c *refCost1542){
 c.wholeBytes+=int64(len(raw));c.requests++;n:=(int(e.logical)+refUnitSize-1)/refUnitSize;c.allUnits+=int64(n);c.neededUnits+=int64(bits.OnesCount64(mask))
 if e.stored==e.logical{c.rawPages++;for i:=range c.selectedBytes{c.selectedBytes[i]+=int64(len(raw));c.selectedCalls[i]++};return}
 c.codePages++; var cols scCols;b,ok:=cols.parse(raw);if !ok||len(b)<n*refUnitEntry{t.Fatal("native page metadata")};header:=len(raw)-len(b)+n*refUnitEntry;at:=header
 ranges:=[]refRange1542{{0,header}}
 for i:=0;i<n;i++{v:=int(binary.LittleEndian.Uint16(b[i*refUnitEntry:]));l:=v&^refUnitRaw;if l>len(raw)-at{t.Fatal("native span")};if mask>>i&1!=0{ranges=append(ranges,refRange1542{at,at+l})};at+=l}
 if at!=len(raw){t.Fatal("exact partition")}
 // Native decoder independently proves selected bytes; the whole physical page remains available and is not replaced.
 out:=make([]byte,int(e.logical));if err:=decodeRefUnits(raw,int(e.logical),anchor,mask,func(u int)[]byte{return out[u*refUnitSize:min((u+1)*refUnitSize,len(out))]});err!=nil{t.Fatal(err)}
 full,err:=decodeRefRecord(e.codec,raw,e.logical,e.sha,func()([]byte,error){return anchor,nil});if err!=nil{t.Fatal(err)}
 for u:=0;u<n;u++{if mask>>u&1!=0&&!bytes.Equal(refUnitOf(full,u,refUnitSize),refUnitOf(out,u,refUnitSize)){t.Fatal("exact selected unit")}}
 for i,gap:=range []int{0,1024,4096}{lo,hi:=ranges[0].lo,ranges[0].hi;sz,calls:=0,0;for _,r:=range ranges[1:]{if r.lo-hi<=gap{hi=r.hi}else{sz+=hi-lo;calls++;lo,hi=r.lo,r.hi}};sz+=hi-lo;calls++;if sz>=len(raw){sz=len(raw);calls=1};c.selectedBytes[i]+=int64(sz);c.selectedCalls[i]+=int64(calls)}
}

type refPhysical1545 struct{pack int32; off uint64; digest [32]byte; spans [3][][2]uint64}
func appendSpan1545(r *refPhysical1545,arm int,off uint64,n uint64){if n>0{r.spans[arm]=append(r.spans[arm],[2]uint64{off,off+n})}}
func appendAll1545(r *refPhysical1545,off uint64,n uint64){for i:=range r.spans{appendSpan1545(r,i,off,n)}}
func spans1545(t *testing.T,r *refPhysical1545,e packEntry,raw []byte,mask uint64){
 appendSpan1545(r,0,e.off,uint64(len(raw)))
 if e.stored==e.logical{for i:=1;i<3;i++{appendSpan1545(r,i,e.off,uint64(len(raw)))};return}
 n:=(int(e.logical)+refUnitSize-1)/refUnitSize;var c scCols;b,ok:=c.parse(raw);if !ok||len(b)<n*refUnitEntry{t.Fatal("physical page metadata")};at:=len(raw)-len(b)+n*refUnitEntry
 rr:=[]refRange1542{{0,at}}
 for i:=0;i<n;i++{v:=int(binary.LittleEndian.Uint16(b[i*refUnitEntry:]));l:=v&^refUnitRaw;if l>len(raw)-at{t.Fatal("range geometry")};if mask>>i&1!=0&&l>0{rr=append(rr,refRange1542{at,at+l})};at+=l}
 if at!=len(raw){t.Fatal("range sum")}
 for i,gap:=range []int{0,4096}{merged:=[]refRange1542{rr[0]};for _,v:=range rr[1:]{z:=&merged[len(merged)-1];if v.lo-z.hi<=gap{z.hi=v.hi}else{merged=append(merged,v)}};for _,v:=range merged{appendSpan1545(r,i+1,e.off+uint64(v.lo),uint64(v.hi-v.lo))}}
}
type pageKey1545 struct{pack int32; idx uint64}
func sim1545(rows []refPhysical1545,arm int,align,capacity uint64)(misses,runs,logical uint64){
 ll:=list.New();cache:=map[pageKey1545]*list.Element{}
 for _,r:=range rows{set:=map[uint64]bool{};for _,v:=range r.spans[arm]{for p:=(v[0]+align)/uint64(remotePageBytes);p<=(v[1]+align-1)/uint64(remotePageBytes);p++{set[p]=true}}
  pages:=make([]uint64,0,len(set));for p:=range set{pages=append(pages,p)};slices.Sort(pages);logical+=uint64(len(pages));var prev uint64;first:=true
  for _,p:=range pages{k:=pageKey1545{r.pack,p};if e:=cache[k];e!=nil{ll.MoveToFront(e);continue};misses++;if first||p!=prev+1{runs++};first=false;prev=p
    if capacity>0{cache[k]=ll.PushFront(k);if uint64(ll.Len())>capacity{x:=ll.Back();delete(cache,x.Value.(pageKey1545));ll.Remove(x)}}}
 }
 return
}
func panel1545(t *testing.T,label string,rows []refPhysical1545){
 for _,order:=range []string{"digest","physical"}{
  if order=="digest"{slices.SortFunc(rows,func(a,b refPhysical1545)int{return bytes.Compare(a.digest[:],b.digest[:])})}else{slices.SortFunc(rows,func(a,b refPhysical1545)int{if a.pack<b.pack{return -1};if a.pack>b.pack{return 1};if a.off<b.off{return -1};if a.off>b.off{return 1};return 0})}
  for _,align:=range []uint64{0,4096,8192,12288}{for _,cap:=range []uint64{0,64,256,1024}{for arm:=0;arm<3;arm++{m,r,l:=sim1545(rows,arm,align,cap);t.Logf("physical1545 cohort=%s order=%s align=%d cap_pages=%d arm=%d records=%d demand_pages=%d miss_pages=%d optimistic_runs=%d page_bytes=%d",label,order,align,cap,arm,len(rows),l,m,r,m*uint64(remotePageBytes))}}}
 }
}
func testRefCost1545(t *testing.T,label string,objs map[string][]byte){
 dir:=t.TempDir();s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)};if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 names:=make([]string,0,len(objs));for n:=range objs{names=append(names,n)};slices.Sort(names)
 for _,n:=range names{if _,e=s.PutObject("b",n,objs[n],"",nil);e!=nil{t.Fatal(e)}};if e=s.Close();e!=nil{t.Fatal(e)}
 opt:=defaultCompactOptions();opt.MinBytes=1;if _,e=compactStore(dir,opt);e!=nil{t.Fatal(e)}
 if _,e=repackStore(dir,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true,Recompress:true});e!=nil{t.Fatal(e)}
 if _,e=gcCollect(dir,true);e!=nil{t.Fatal(e)};s,e=OpenStore(dir);if e!=nil{t.Fatal(e)};defer s.Close()
 st:=s.packSnap();c:=refCost1542{};var traces []refPhysical1545;var rel,all int;for sum,loc:=range st.primaries(){all++;if loc.codec!=packCodecRel2{continue};rel++
 d,e:=st.dictFor(loc.pack)(packRefKey);if e!=nil{t.Fatal(e)};if d.ref==nil{t.Fatal("reference missing")};ref:=d.ref.at(loc.off);if !ref.anchored(){continue}
 got,stored,e:=st.readPackedRecordP(*sum,loc,nil,nil,false);if e!=nil||sha256.Sum256(got)!=*sum{t.Fatal("native read",e)}
 q:=*ref;old:=q.units;var need []int;q.units=func(g [][]byte,ns []int)error{need=slices.Clone(ns);return old(g,ns)}
 out:=make([]byte,len(got));if e=decodeRel2(out,stored,&q);e!=nil||!bytes.Equal(out,got){t.Fatal("native trace exact",e)};c.rows++;c.programBytes+=int64(len(stored));r:=refPhysical1545{pack:loc.pack,off:loc.off,digest:*sum};hdr:=st.locEntry(*sum,loc).recHdr();appendAll1545(&r,loc.off-uint64(hdr),uint64(loc.stored)+uint64(hdr));if mode,k:=binary.Uvarint(stored);k>0&&mode&3==relContext{if ref.ctx==nil{t.Fatal("missing context")};appendAll1545(&r,ref.ctx.off,uint64(ref.ctx.stored))}
 anchor,e:=ref.anchor();if e!=nil{t.Fatal(e)};c.anchorBytes+=int64(ref.pages[0].stored);appendAll1545(&r,ref.pages[0].off,uint64(ref.pages[0].stored))
 masks:=map[int]uint64{};for _,u:=range need{p,k:=ref.locate(u);if p>0{masks[p]|=1<<k}}
 f,e:=os.Open(st.packs[loc.pack].path);if e!=nil{t.Fatal(e)}
 for p,m:=range masks{ent:=ref.pages[p];raw:=make([]byte,ent.stored);if _,e=f.ReadAt(raw,int64(ent.off));e!=nil{f.Close();t.Fatal(e)};pageCost1542(t,ent,raw,anchor,m,&c);spans1545(t,&r,ent,raw,m)};f.Close();traces=append(traces,r)
 }
 v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("deep",e,v.Issues)}
 for _,n:=range names{_,b,e:=s.GetObject("b",n);if e!=nil||!bytes.Equal(b,objs[n]){t.Fatal("exact object",n,e)}}
 t.Logf("ref1542 cohort=%s objects=%d records=%d rel2=%d stats=%+v",label,len(objs),all,rel,c);panel1545(t,label,traces)
}
func TestBacklogPackRefCost1547(t *testing.T){
 type row struct{Cohort,Name,Sha string;Version,Offset,Length int}
 var rows []row;b,e:=os.ReadFile("fixture-slices.json");if e!=nil||json.Unmarshal(b,&rows)!=nil{t.Fatal("fixture manifest",e)}
 src:=map[int][]byte{};cohorts:=map[string]map[string][]byte{}
 for _,r:=range rows{if src[r.Version]==nil{src[r.Version],e=os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go",r.Version));if e!=nil{t.Fatal(e)}}
 p:=src[r.Version][r.Offset:r.Offset+r.Length];h:=sha256.Sum256(p);if hex.EncodeToString(h[:])!=r.Sha{t.Fatal("exact source slice",r.Name)}
 if cohorts[r.Cohort]==nil{cohorts[r.Cohort]=map[string][]byte{}};cohorts[r.Cohort][r.Name]=p}
 for _,id:=range []string{"changed","uniform"}{testRefCost1545(t,"real-df-source-"+id,cohorts[id])}
}

package main

import("bytes";"crypto/sha256";"encoding/binary";"fmt";"io/fs";"math/bits";"os";"path/filepath";"runtime";"slices";"strings";"testing")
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
func testRefCost1542(t *testing.T,label string,objs map[string][]byte){
 dir:=t.TempDir();s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)};if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 names:=make([]string,0,len(objs));for n:=range objs{names=append(names,n)};slices.Sort(names)
 for _,n:=range names{if _,e=s.PutObject("b",n,objs[n],"",nil);e!=nil{t.Fatal(e)}};if e=s.Close();e!=nil{t.Fatal(e)}
 opt:=defaultCompactOptions();opt.MinBytes=1;if _,e=compactStore(dir,opt);e!=nil{t.Fatal(e)}
 if _,e=repackStore(dir,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true,Recompress:true});e!=nil{t.Fatal(e)}
 if _,e=gcCollect(dir,true);e!=nil{t.Fatal(e)};s,e=OpenStore(dir);if e!=nil{t.Fatal(e)};defer s.Close()
 st:=s.packSnap();c:=refCost1542{};var rel,all int;for sum,loc:=range st.primaries(){all++;if loc.codec!=packCodecRel2{continue};rel++
 d,e:=st.dictFor(loc.pack)(packRefKey);if e!=nil{t.Fatal(e)};if d.ref==nil{t.Fatal("reference missing")};ref:=d.ref.at(loc.off);if !ref.anchored(){continue}
 got,stored,e:=st.readPackedRecordP(*sum,loc,nil,nil,false);if e!=nil||sha256.Sum256(got)!=*sum{t.Fatal("native read",e)}
 q:=*ref;old:=q.units;var need []int;q.units=func(g [][]byte,ns []int)error{need=slices.Clone(ns);return old(g,ns)}
 out:=make([]byte,len(got));if e=decodeRel2(out,stored,&q);e!=nil||!bytes.Equal(out,got){t.Fatal("native trace exact",e)};c.rows++;c.programBytes+=int64(len(stored))
 anchor,e:=ref.anchor();if e!=nil{t.Fatal(e)};c.anchorBytes+=int64(ref.pages[0].stored)
 masks:=map[int]uint64{};for _,u:=range need{p,k:=ref.locate(u);if p>0{masks[p]|=1<<k}}
 f,e:=os.Open(st.packs[loc.pack].path);if e!=nil{t.Fatal(e)}
 for p,m:=range masks{ent:=ref.pages[p];raw:=make([]byte,ent.stored);if _,e=f.ReadAt(raw,int64(ent.off));e!=nil{f.Close();t.Fatal(e)};pageCost1542(t,ent,raw,anchor,m,&c)};f.Close()
 }
 v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("deep",e,v.Issues)}
 for _,n:=range names{_,b,e:=s.GetObject("b",n);if e!=nil||!bytes.Equal(b,objs[n]){t.Fatal("exact object",n,e)}}
 t.Logf("ref1542 cohort=%s objects=%d records=%d rel2=%d stats=%+v",label,len(objs),all,rel,c)
}
func TestBacklogPackRefCost1542(t *testing.T){
 testRefCost1542(t,"generated-related-yaml",df194Collection(11,180))
 goFiles:=map[string][]byte{};root:=filepath.Join(runtime.GOROOT(),"src")
 e:=filepath.WalkDir(root,func(p string,d fs.DirEntry,e error)error{if e!=nil{return e};if d.IsDir()||len(goFiles)>=180||!strings.HasSuffix(p,".go"){return nil};f,e:=d.Info();if e!=nil{return e};if f.Size()<4096||f.Size()>256<<10{return nil};b,e:=os.ReadFile(p);if e!=nil{return e};n,e:=filepath.Rel(root,p);if e!=nil{return e};goFiles[fmt.Sprintf("go/%s",filepath.ToSlash(n))]=b;return nil})
 if e!=nil||len(goFiles)<100{t.Fatal("real corpus",len(goFiles),e)};testRefCost1542(t,"real-go-stdlib",goFiles)
}

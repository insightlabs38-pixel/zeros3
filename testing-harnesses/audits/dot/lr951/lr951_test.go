package main

import (
 "bytes"
 "fmt"
 "os"
 "slices"
 "testing"
)

func TestLR951PostorderWitness(t *testing.T) {
 files,e:=os.ReadDir("../../ma3782/upstream");mustOK(t,e)
 for _,shape:=range []int{-1,0,512,3500}{
  t.Run(fmt.Sprint(shape),func(t *testing.T){
   var keys [][]byte
   if shape<0{
    for _,f:=range files{if !f.IsDir(){keys=append(keys,[]byte(f.Name()))}}
   }else{
    for i:=range 8192 {
     if shape==0{
      key:=sha256Sum([]byte(fmt.Sprint(i)))
      keys=append(keys,fmt.Appendf(nil,"%x",key[:16]))
     }else{
      keys=append(keys,fmt.Appendf(nil,"%04d/%s/%05d",i/32,bytes.Repeat([]byte{'i'},shape),i))
     }
    }
   }
   slices.SortFunc(keys,bytes.Compare)
   type frame struct{id [32]byte; payload []byte}
   var frames []frame
   pages:=map[[32]byte][]byte{}
   tree:=newMetadataTree([32]byte{6,5,3,7},func(id [32]byte,p []byte)error{
    q:=bytes.Clone(p);frames=append(frames,frame{id,q});pages[id]=q;return nil
   })
   for i,k:=range keys{
    v:=objectEntry{manifestUUID:fmt.Sprintf("%032x",i+1),etag:"tag",size:int64(i),manifestSHA256:sha256Sum(k)}
    mustOK(t,tree.add(k,&v))
   }
   root,e:=tree.finish();mustOK(t,e)

   n, np, e:=walkMetadataTree(root.sum,func(id [32]byte)([]byte,error){return pages[id],nil},func(k []byte,v *objectEntry)error{
    if v.size<0||v.size>=int64(len(keys))||!bytes.Equal(k,keys[v.size]){return fmt.Errorf("reference disagrees")}
    return nil
   })
   mustOK(t,e)
   if n!=uint64(len(keys))||np!=len(frames){t.Fatal("reference did not verify all pages and keys")}
   type witness struct{first []byte; begin,end int; level uint8}
   check:=func(physical []frame)(bool,int,int,int){
    pending:=map[[32]byte]witness{}
    seen:=map[[32]byte]bool{} // includes previously consumed IDs.
    rows, peakKeys, peakPending, payload, keyBytes:=0,0,0,0,0
    for _,f:=range physical{
     payload+=len(f.payload)
     if sha256Sum(f.payload)!=f.id||seen[f.id]{return false,0,0,0}
     seen[f.id]=true
     level, entries, err:=decodeMetadataPage(f.payload)
     if err!=nil||len(entries)==0{return false,0,0,0}
     r:=witness{first:bytes.Clone(entries[0].key),level:level}
     if level==0{
      r.begin=rows
      for _,en:=range entries{
       if rows>=len(keys)||!bytes.Equal(keys[rows],en.key)||en.object.size!=int64(rows)||en.object.manifestSHA256!=sha256Sum(keys[rows]){return false,0,0,0}
       rows++
      }
      r.end=rows
     }else{
      for i,en:=range entries{
       w,ok:=pending[en.child]
       if !ok||w.level!=level-1||!bytes.Equal(en.key,w.first)||en.count!=uint64(w.end-w.begin){return false,0,0,0}
       if i==0{r.begin=w.begin}else if w.begin!=r.end{return false,0,0,0}
       r.end=w.end
       delete(pending,en.child);keyBytes-=len(w.first)
      }
     }
     pending[f.id]=r;keyBytes+=len(r.first);peakKeys=max(peakKeys,keyBytes);peakPending=max(peakPending,len(pending))
    }
    r,ok:=pending[root.sum]
    return ok&&len(pending)==1&&r.begin==0&&r.end==len(keys)&&rows==len(keys),peakPending,peakKeys,payload
   }
   ok,width,wall,payload:=check(frames)
   if !ok{t.Fatal("writer order did not satisfy witnesses")}
   reversed:=slices.Clone(frames);slices.Reverse(reversed)
   ok,_,_,_=check(reversed)
   if len(frames)>1&&ok{t.Fatal("reordered archive should fall back, not assume postorder")}
   // Stock accepts the logical tree independently of physical order.
   rn,pn,e:=walkMetadataTree(root.sum,func(id [32]byte)([]byte,error){
      for _,f:=range reversed{if f.id==id{return f.payload,nil}}
      return nil,fmt.Errorf("missing archive frame")
   },func([]byte,*objectEntry)error{return nil})
   mustOK(t,e)
   if rn!=n||pn!=np{t.Fatal("legacy reorder control changed")}
   t.Logf("LR951 price shape=%d rows=%d frames=%d payload=%d peak-witness=%d peak-keybytes=%d",shape,len(keys),len(frames),payload,width,wall)
   t.Logf("LR951 exact: writer-order witness and legacy reorder control")
  })
 }
}

package main

import (
 "bytes"
 "fmt"
 "slices"
 "testing"
)

func TestMA3952FrameOwnership(t *testing.T){
 for _,shape:=range []int{0,8,255,1024}{
   var keys [][]byte
   for i:=range 3072{
      suffix:=sha256Sum([]byte(fmt.Sprint(i)))
      key:=fmt.Appendf(nil,"%03d/%s/%x",i/64,bytes.Repeat([]byte{0x8b},shape),suffix[:9])
      keys=append(keys,key)
   }
   slices.SortFunc(keys,bytes.Compare)
   pages:=map[[32]byte][]byte{}
   index:=make(map[string]objectEntry,len(keys))
   b:=newMetadataTree([32]byte{9,7,4,1},func(id [32]byte,p []byte)error{pages[id]=bytes.Clone(p);return nil})
   for i,key:=range keys{
     value:=objectEntry{manifestUUID:fmt.Sprintf("%032x",i+1),manifestSHA256:sha256Sum(key),size:int64(i),seq:uint64(i+11),contentType:fmt.Sprintf("application/x-type-%03d",i%51),etag:fmt.Sprintf("etag-%06d",i)}
     index[string(key)]=value
     mustOK(t,b.add(key,&value))
   }
   root,e:=b.finish();mustOK(t,e)
   next:=0
   frame:=make([]byte,metaPageLimit)
   n,p,e:=walkMetadataTree(root.sum,func(id [32]byte)([]byte,error){
      p,ok:=pages[id];if !ok{return nil,fmt.Errorf("test lost encoded page")}
      copy(frame,p);return frame[:len(p)],nil
   },func(k []byte,e *objectEntry)error{
      v,ok:=index[string(k)]
      if next>=len(keys)||!bytes.Equal(k,keys[next])||!ok||v!=*e{return fmt.Errorf("key or value changed at %d",next)}
      next++;return nil
   })
   mustOK(t,e)
   if n!=uint64(len(keys))||next!=len(keys)||p!=len(pages)||p<2{t.Fatal("expected exact multi-page walk")}
   for _,page:=range pages{
     body:=bytes.Clone(page)
     lvl,rows,e:=decodeMetadataPage(body);mustOK(t,e)
     clear(body)
     if lvl!=0{continue}
     for _,r:=range rows{
       v,ok:=index[string(r.key)]
       if !ok||*r.object!=v{t.Fatal("decoded key or value borrowed mutable frame bytes")}
     }
     if len(rows)>1{
       k:=bytes.Clone(rows[1].key)
       rows[0].key[0]^=0x61
       if !bytes.Equal(rows[1].key,k){t.Fatal("decoded row now aliases its predecessor")}
     }
   }
 }
 t.Log("MA3952 exact: walker reuses one input frame across all children")
}

package main
import(
 "container/list"
 "fmt"
 "slices"
 "sync"
 "testing"
 "time"
)
type ma1735Slice struct{
 sync.Mutex
 m map[remoteReadIndexKey]*remoteReadIndex
 order []remoteReadIndexKey
 used int64
}
func(c *ma1735Slice)get(k remoteReadIndexKey)*remoteReadIndex{
 c.Lock();defer c.Unlock()
 if x:=c.m[k];x!=nil{
  if i:=slices.Index(c.order,k);i>=0{c.order=append(slices.Delete(c.order,i,i+1),k)}
  return x
 }
 return nil
}
func(c *ma1735Slice)put(k remoteReadIndexKey,v *remoteReadIndex,budget int64)*remoteReadIndex{
 c.Lock();defer c.Unlock()
 if old:=c.m[k];old!=nil{return old}
 c.m[k],c.order,c.used=v,append(c.order,k),c.used+v.bytes
 for c.used>budget&&len(c.order)>1{
  old:=c.order[0];c.order=c.order[1:];c.used-=c.m[old].bytes;delete(c.m,old)
 }
 return v
}
type ma1735Node struct{
 key remoteReadIndexKey
 value *remoteReadIndex
}
type ma1735List struct{
 sync.Mutex
 m map[remoteReadIndexKey]*list.Element
 order list.List
 used int64
}
func(c *ma1735List)get(k remoteReadIndexKey)*remoteReadIndex{
 c.Lock();defer c.Unlock()
 e:=c.m[k]
 if e==nil{return nil}
 c.order.MoveToBack(e)
 return e.Value.(*ma1735Node).value
}
func(c *ma1735List)put(k remoteReadIndexKey,v *remoteReadIndex,budget int64)*remoteReadIndex{
 c.Lock();defer c.Unlock()
 if old:=c.m[k];old!=nil{return old.Value.(*ma1735Node).value}
 c.m[k]=c.order.PushBack(&ma1735Node{k,v});c.used+=v.bytes
 for c.used>budget&&c.order.Len()>1{
  e:=c.order.Front();x:=e.Value.(*ma1735Node);c.used-=x.value.bytes;delete(c.m,x.key);c.order.Remove(e)
 }
 return v
}
func TestMA1735IndexCacheLRU(t *testing.T){
 for _,n:=range []int{64,512,4096}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   key,val:=make([]remoteReadIndexKey,n+33),make([]remoteReadIndex,n+33)
   for i:=range key{
    key[i]=remoteReadIndexKey{fmt.Sprintf("immutable-%06d",i),fmt.Sprintf("index-%06d",i)}
    val[i].bytes=int64(5025+i%473)
   }
   old:=&ma1735Slice{m:map[remoteReadIndexKey]*remoteReadIndex{}}
   next:=&ma1735List{m:map[remoteReadIndexKey]*list.Element{}}
   budget:=int64(n)*5270
   add:=func(i int){if old.put(key[i],&val[i],budget)!=next.put(key[i],&val[i],budget){t.Fatal("different cache entry retained")}}
   for i:=range n{add(i)}
   for i:=range 8192{
    idx:=(i*3059+19)%len(key)
    if old.get(key[idx])!=next.get(key[idx]){t.Fatal("different LRU result")}
    if i%3==0{add(idx)}
    if old.used!=next.used||len(old.order)!=next.order.Len(){t.Fatal("different budget state")}
    if i%64==0{
     j:=0;for e:=next.order.Front();e!=nil;e=e.Next(){if old.order[j]!=e.Value.(*ma1735Node).key{t.Fatal("different eviction order")};j++}
    }
   }
   for pair:=range 7{
    for step:=range 2{
     arm:=(pair+step)%2
     get:=old.get;if arm==1{get=next.get}
     start:=time.Now();hits:=0
     for i:=range 65536{
      if get(key[(i*1951+19)%len(key)])!=nil{hits++}
     }
     ns:=time.Since(start).Nanoseconds()
     if hits==0{t.Fatal("no cache hits")}
     t.Logf("MA1735 row entries=%d pair=%d arm=%d ns=%d hits=%d",n,pair,arm,ns,hits)
    }
   }
  })
 }
}

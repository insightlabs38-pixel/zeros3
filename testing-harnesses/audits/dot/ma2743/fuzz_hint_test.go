package prefixfuzz

import "testing"

func FuzzMA2743HintExactMembership(t *testing.F) {
 t.Add([]byte{0,0,0,0})
 t.Add([]byte{2,1,2,3,4,5,6,7,0,8,1,9})
 t.Add([]byte("same source id long prefix known seal tag some different bytes"))
 t.Fuzz(func(t *testing.T,data []byte){
  if len(data)==0||len(data)>4096{return}
  st:=&packState{}
  var stream []byte
  stream=append(stream,data...)
  // Make short segment-style names, wide opaque IDs, duplicate identities
  // and records in different tiers; cap synthetic population at 64.
  for i:=0;len(stream)>1&&i<64;i++{
   h:=stream[0];r:=stream[1];stream=stream[2:]
   n:=min(int(h&63),len(stream))
   s:=string(stream[:n]);stream=stream[n:]
   if i>0&&r&4!=0{s=st.packs[int(r)%i].id}
   st.packs=append(st.packs,packInfo{s,tier(r%3)})
   if i%64==0{st.gone=append(st.gone,0)}
   if r&16!=0{st.gone[i/64]|=1<<uint(i%64)}
  }
  covered:=int(data[0])%(len(st.packs)+1)
  f:=newPackIDPrefix(st.packs[:covered])
  var queries []packInfo
  for _,x:=range st.packs{
   queries=append(queries,x,packInfo{x.id,tier((x.tier+1)%3)},packInfo{x.id+"z",x.tier})
  }
  for _,x:=range queries{
   want:=false
   for j,p:=range st.packs{
    if p==x&&!st.isGone(uint32(j)){want=true;break}
   }
   if packIDAlreadyPresent(st,f,x)!=want{t.Fatal("filtered/exact mismatch",len(st.packs),covered,x)}
  }
 })
}

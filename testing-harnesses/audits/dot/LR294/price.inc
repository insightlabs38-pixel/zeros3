func lr294Gate(b []byte) bool {
 n:=len(b)/8
 if n<32{return false}
 count:=0
 for j:=range 16{
  u:=binary.LittleEndian.Uint64(b[(j*(n-1)/15)*8:])
  v:=math.Float64frombits(u)
  if math.Abs(v)<=float64(1<<53)/100 {
   scaled:=math.RoundToEven(v*100)
   if math.Float64bits(scaled/100)==u{count++}
  }
 }
 return count>=14
}

func lr294Price(t *testing.T,label,writer string,all map[repPQID][]byte, leaves map[repPQID]*lr293Leaf, wire []byte) {
 cands:=make([]compactCandidate,0,len(all))
 for id,v:=range all{cands=append(cands,compactCandidate{sum:id,size:int64(len(v))})}
 for i:=range cands {cands[i].rank=1}
 // Exact hash ordering for deterministic context training.
 slices.SortFunc(cands,func(a,b compactCandidate)int{return bytes.Compare(a.sum[:],b.sum[:])})
 read:=func(id [32]byte)([]byte,error){b,ok:=all[id];if !ok{return nil,fmt.Errorf("member absent")};return b,nil}
 hp:=newPackCompressor()
 hd:=chooseSmallRecordContext(cands,read,hp)
 if hd!=nil{hp.preset=true;hp.blk=hd}
 cd:=selectNativeDict(cands,read,nativeDictMaxBytes)
 cp:=&packCompressor{native:true,blockLog:12,blk:cd}
 h0:=newPackCompressor()
 c0:=&packCompressor{native:true,blockLog:12}
 mk:=func(d *packDict) packDictFunc{
  if d==nil{return nil}
  return func(id [32]byte)(packDictValue,error){
   if id!=d.sha || sha256.Sum256(d.data)!=id{return packDictValue{},fmt.Errorf("invalid paid dictionary")}
   v:=packDictValue{data:d.data,model:d.model};if d.model!=nil{v.wins=newDictWins(d.data)}
   return v,nil
  }
 }
 hpGet,cpGet:=mk(hd),mk(cd)
 recipeCost:=len(wire)+packFixedBytes
 h0B,c0B,hB,cB,hnew,cnew:=recipeCost,recipeCost,recipeCost,recipeCost,recipeCost,recipeCost
 if hd!=nil{cost:=2*len(hd.data)+len(packDictCopyMagic)+2*packRecordBytes;hB+=cost;hnew+=cost}
 if cd!=nil{cost:=2*len(cd.stream)+len(nativeDictCopyMagic)+2*packRecordBytes;cB+=cost;cnew+=cost}
 var tries,ch,cc int
 for _,v:=range cands{
  b:=all[v.sum]
  later:=func(enc *packCompressor,d packDictFunc)int{
   x,k:=enc.encode(b)
   got,e:=decodePackPayloadD(k,x,uint32(len(b)),v.sum,nil,d,true)
   if e!=nil||!bytes.Equal(got,b){t.Fatalf("paid original record not exact codec=%d: %v",k,e)}
   return len(x)+packRecordBytes
  }
  ph,pc:=later(hp,hpGet),later(cp,cpGet)
  hB+=ph;cB+=pc
  h0B+=later(h0,nil);c0B+=later(c0,nil)
  h,c:=ph,pc
  if l:=leaves[v.sum];l!=nil&&len(l.alt)>0{
   tries++
   k:=len(l.alt)+packRecordBytes
   if k<=ph-max(1,len(b)/16){h=k;ch++}
   if k<=pc-max(1,len(b)/16){c=k;cc++}
  }
  hnew+=h;cnew+=c
 }
 t.Logf("LR294 family=%s writer=%s leaves=%d attempts=%d valuesPayload=%d packRecords=%d hotIndependent=%d hotPaid=%d hotCandidate=%d hotAccepted=%d hotDict=%t coldIndependent=%d coldPaid=%d coldCandidate=%d coldAccepted=%d coldDict=%t",label,writer,len(leaves),tries,len(wire),len(all),h0B,hB,hnew,ch,hd!=nil,c0B,cB,cnew,cc,cd!=nil)
}

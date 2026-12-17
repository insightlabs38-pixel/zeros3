// Tests only: append this source to the pinned engine before compiling.
var groupedCarryMA4758, groupedCarryStrictMA4758, groupedCarryTailMA4758 bool
var groupedCarryStatsMA4758 struct{groups,fallback atomic.Int64}

// No compression, no parallel stage callbacks, no cadence change. This
// only groups physically adjacent raw records from a single sealed remote
// source. Any mixed placement, invalid framing, or other uncertainty falls
// back to the exact existing CAS reader.
func(s *Store) groupedCarryReaderMA4758(batch []compactCandidate,base func([32]byte)([]byte,error)) func([32]byte)([]byte,error){
  const maxSpan=128<<10
  st:=s.packSnap()
  type row struct{e packEntry; body *remoteBody; lo,hi int64}
  rows:=make([]row,len(batch))
  for i,c:=range batch{
    if s.chunkRetired(c.sum){continue}
    var small [4]packLoc
    locs:=st.appendLocs(small[:0],c.sum)
    if len(locs)!=1 {continue}
    l:=locs[0]
    if l.tier!=tierCold||l.codec!=packCodecRaw||st.packs[l.pack].open||int64(l.stored)!=c.size {continue}
    // Preserve the CAS reader's priority for a loose copy.
    if _,e:=os.Lstat(s.chunkPath(c.sum));!errors.Is(e,fs.ErrNotExist){continue}
    b:=remoteBodyAt(st.packs[l.pack].path)
    if b==nil {continue}
    e:=st.locEntry(c.sum,l)
    lo,hi:=int64(e.off)-e.recHdr(),int64(e.off)+int64(e.stored)
    if lo<packHeaderSize||hi>b.side.IndexOffset||hi-lo>maxSpan {continue}
    rows[i]=row{e,b,b.side.Offset+lo,b.side.Offset+hi}
  }
  if groupedCarryStrictMA4758 {
    for i,r:=range rows {
      if r.body==nil || (i>0&&(rows[i-1].body!=r.body||rows[i-1].hi!=r.lo)){ return base }
    }
  }
  starts:=map[[32]byte][]row{}
  for i:=0;i<len(rows);{
   r:=rows[i]
   if r.body==nil {i++;continue}
   j:=i+1
   for j<len(rows)&&rows[j].body==r.body&&rows[j].lo==rows[j-1].hi&&rows[j].hi-r.lo<=maxSpan {j++}
   if j-i>1 || (groupedCarryTailMA4758 && groupedCarryStrictMA4758 &&
          len(starts)>0 && j==len(rows)) {starts[r.e.sha]=rows[i:j]}
   i=j
  }
  if len(starts)==0{return base}
  var active []row
  var buf []byte
  return func(sum [32]byte)([]byte,error){
   if s.packSnap()!=st||s.chunkRetired(sum){active=nil;return base(sum)}
   lenA:=len(active)
   for i:=0;i<lenA;i++{
    if r:=active[i];r.e.sha==sum{
      pos:=r.lo-active[0].lo
      return buf[pos+r.e.recHdr():pos+r.hi-r.lo],nil
    }
   }
   batch:=starts[sum]
   if len(batch)==0{return base(sum)}
   active=nil
   r,last:=batch[0],batch[len(batch)-1]
   dest:=slices.Grow(buf[:0],int(last.hi-r.lo))[:last.hi-r.lo]
   remote,e:=remoteStoreFor(r.body.root)
   if e==nil {e=remote.readAt(r.body.side.Key,r.body.side.ObjectSize,dest,r.lo,false)}
   if e==nil{
     for _,item:=range batch{
       pos:=item.lo-r.lo
       x:=dest[pos:pos+item.hi-item.lo]
       if !packRecordHeaderOK(x,item.e)||sha256.Sum256(x[item.e.recHdr():])!=item.e.sha{
         e=errors.New("test grouped carry record did not authenticate")
         break
       }
     }
   }
   buf=dest
   if e!=nil{groupedCarryStatsMA4758.fallback.Add(1);return base(sum)}
   groupedCarryStatsMA4758.groups.Add(1)
   active=batch
   return buf[r.e.recHdr():r.hi-r.lo],nil
  }
}

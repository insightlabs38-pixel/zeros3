from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1081/src/zeros3.go').read_text()
o='''func (d *repPQdecoder) readValues(cs *repPQcolState, k int) (repPQrecs, error) {
	r := repPQnewRecs(cs.spec)'''
n=o+'''
    mode:=ma1092Mode.Load()
    if cs.spec.Phys==repPQTByteArr&&k>=64&&k<=65536 {
      if mode&1!=0 {r.ends=make([]int,0,k)}
      if mode&2!=0 {
       for r.n<k {
        rec,_,err:=cs.v.next()
        if errors.Is(err,io.EOF){return r,repPQrecipeErr("the value stream ends before the page does")}
        if err!=nil{return r,err}
        if int64(len(r.buf))+int64(len(rec))>d.lim.MaxPage{return r,repPQlimitErr("canonical page bytes")}
        r.add(rec)
        start:=cs.v.gp
        at:=start
        packed:=cs.v.grp
        room:=d.lim.MaxPage-int64(len(r.buf))
        // Validate complete length words and value spans inside this group only.
        // Leave a short tail or over-budget value for the usual checked next.
        for r.n<k && len(packed)-at>=4 {
          size:=4+uint64(binary.LittleEndian.Uint32(packed[at:]))
          if size>uint64(len(packed)-at)||int64(at-start)+int64(size)>room{break}
          at+=int(size)
          r.ends=append(r.ends,len(r.buf)+at-start)
          r.n++
        }
        if at>start{r.buf=append(r.buf,packed[start:at]...);cs.v.gp=at;ma1092Copied.Add(int64(at-start))}
       }
       cs.vnext+=uint64(k)
       return r,nil
      }
    }
'''
assert s.count(o)==1
(p/'src'/'zeros3.go').write_text(s.replace(o,n,1))

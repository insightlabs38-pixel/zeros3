from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
o='''func (d *repPQdecoder) readValues(cs *repPQcolState, k int) (repPQrecs, error) {
	r := repPQnewRecs(cs.spec)'''
n=o+'''
    mode:=ma1077Mode.Load()
    if k>=32&&r.fixed>0&&k<=1<<20/r.fixed&&int64(k)<=d.lim.MaxPage/int64(r.fixed) {
      if mode&1!=0 {r.buf=make([]byte,0,k*r.fixed)}
      if mode&8!=0&&cs.spec.Phys!=repPQTBoolean&&cs.spec.Phys!=repPQTByteArr {
        for r.n<k {
          // Stock next handles node/group transitions and the first record.
          rec,_,err:=cs.v.next()
          if errors.Is(err,io.EOF){return r,repPQrecipeErr("the value stream ends before the page does")}
          if err!=nil{return r,err}
          r.add(rec)
          // The fixed-width parser checks only len >= width and reports one item.
          // Copy only complete records and leave any remainder for checked next.
          take:=min(k-r.n,(len(cs.v.grp)-cs.v.gp)/r.fixed)
          end:=cs.v.gp+take*r.fixed
          r.buf=append(r.buf,cs.v.grp[cs.v.gp:end]...)
          cs.v.gp=end
          r.n+=take
        }
        cs.vnext+=uint64(k)
        return r,nil
      }
    }
'''
assert s.count(o)==1
(p/'src'/'zeros3.go').write_text(s.replace(o,n,1))

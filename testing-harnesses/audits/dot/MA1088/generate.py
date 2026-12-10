from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
pos=s.index('// Port source: zeros3-z3/parquetz3/decode.go\ntype repPQcolState struct')
s=s[:pos]+'''// encodeStandard emits the same Arrow RLE predictor directly from canonical level runs.
// Explicit layouts still use the normal level materialization.
func (lr *repPQlevelReader) encodeStandard(n int,pg *repPQPage,spec repPQcolSpec)([]byte,int,error) {
    e:=repPQnewRLEEnc(spec.levelBW())
    present:=0
    for n>0 {
       if lr.remain==0 {
          rec,items,err:=lr.cur.next()
          if errors.Is(err,io.EOF){return nil,0,repPQrecipeErr("the level stream ends before the page does")}
          if err!=nil{return nil,0,err}
          v,_:=repPQreadUv(rec)
          if int(v&15)>lr.maxDef{return nil,0,repPQrecipeErr("definition level %d above %d",v&15,lr.maxDef)}
          lr.level,lr.remain=uint8(v&15),items
       }
       take:=int(min(uint64(n),lr.remain))
       if int(lr.level)==spec.MaxDef{present+=take}
       v:=uint32(lr.level)
       k:=take
       // After 8 equal inputs, put only increments the repeat count. Process the
       // transition and pending literal group with the unmodified predictor first.
       for k>0 && (e.cur!=v || e.repeat<8){e.put(v);k--}
       e.repeat+=k
       lr.remain-=uint64(take);n-=take
    }
    h:=e.finish()
    if pg.Type==repPQPageDataV2{return h,present,nil}
    return append(binary.LittleEndian.AppendUint32(make([]byte,0,4+len(h)),uint32(len(h))),h...),present,nil
}
'''+s[pos:]
a=s.index('func (d *repPQdecoder) pagePrep')
b=s.index('// repPQpageJob is a page',a)
q=s[a:b]
o='''		pc := repPQpageContent{n: n, present: s.Present}
		if col.MaxDef > 0 {
			if pc.defs, err = cs.l.read(n); err != nil {
				return nil, err
			}
			cs.lnext += uint64(n)
			pc.present = 0
			for _, v := range pc.defs {
				if int(v) == col.MaxDef {
					pc.present++
				}
			}
			if pc.present != s.Present {'''
n='''		pc := repPQpageContent{n: n, present: s.Present}
        directLevels:=ma1088Mode.Load()!=0&&col.MaxDef>0&&!s.Lay.LvlExpl
		if col.MaxDef > 0 {
            if directLevels {
                levels,pc.present,err=cs.l.encodeStandard(n,pg,cs.spec)
                ma1088FastPages.Add(1);ma1088Rows.Add(int64(n))
                if err!=nil{return nil,err}
            }else{
                if pc.defs,err=cs.l.read(n);err!=nil{return nil,err}
                pc.present=0
                for _,v:=range pc.defs{if int(v)==col.MaxDef{pc.present++}}
            }
			cs.lnext += uint64(n)
			if pc.present != s.Present {'''
assert q.count(o)==1
q=q.replace(o,n,1)
o='levels, ok1 = repPQencodeLevels(pg, cs.spec, pc.defs, s.Lay)'
assert q.count(o)==1
q=q.replace(o,'if directLevels{ok1=true}else{'+o+'}',1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])

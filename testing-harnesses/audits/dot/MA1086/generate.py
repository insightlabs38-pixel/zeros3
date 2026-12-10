from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func (lr *repPQlevelReader) read(n int)')
b=s.index('type repPQcolState struct',a)
q=s[a:b]
o='func (lr *repPQlevelReader) read(n int) ([]uint8, error) {'
assert q.count(o)==1
q=q.replace(o,'''func (lr *repPQlevelReader) read(n int,present *int) ([]uint8, error) {
    bulk:=ma1086Mode.Load()&1!=0''',1)
o='''		for i := uint64(0); i < take; i++ {
			out = append(out, lr.level)
		}'''
n='''        if present!=nil&&int(lr.level)==lr.maxDef {*present+=int(take)}
        if bulk&&take>=32 {
          old:=len(out)
          out=out[:old+int(take)]
          part:=out[old:]
          // make allocated zeroed space; a zero-level run need not write it.
          if lr.level!=0 {
           part[0]=lr.level
           for done:=1;done<len(part);{done+=copy(part[done:],part[:done])}
          }
        }else{'''+o+'''
        }'''
assert q.count(o)==1
q=q.replace(o,n,1)
s=s[:a]+q+s[b:]
o='''			if pc.defs, err = cs.l.read(n); err != nil {
				return nil, err
			}
			cs.lnext += uint64(n)
			pc.present = 0
			for _, v := range pc.defs {
				if int(v) == col.MaxDef {
					pc.present++
				}
			}'''
n='''            pc.present=0
            var count *int
            if ma1086Mode.Load()&2!=0 {count=&pc.present}
            if pc.defs, err = cs.l.read(n,count); err != nil {return nil,err}
            cs.lnext+=uint64(n)
            if count==nil {
              for _,v:=range pc.defs{if int(v)==col.MaxDef{pc.present++}}
            }'''
assert s.count(o)==1
(p/'src'/'zeros3.go').write_text(s.replace(o,n,1))

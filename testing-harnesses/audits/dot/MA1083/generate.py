from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1081/src/zeros3.go').read_text()
for o,n in (
 ('cs.v.seek(vpos)','cs.v.seekValue(vpos,cs.spec)'),
 ('cur.seek(s.VPos)','cur.seekValue(s.VPos,cs.spec)'),
):
 assert s.count(o)==1
 s=s.replace(o,n,1)
o='''func (c *repPQcursor) seek(item uint64) (skip uint64, err error) {'''
n=o+'''
    return c.seekWithWidth(item,0)
}
func (c *repPQcursor) seekValue(item uint64,spec repPQcolSpec)(uint64,error){
    width:=0
    if ma1083Mode.Load()!=0&&spec.Phys!=repPQTByteArr {width=spec.width()}
    return c.seekWithWidth(item,width)
}
func (c *repPQcursor) seekWithWidth(item uint64,width int)(skip uint64,err error){
'''
assert s.count(o)==1
a=s.index(o)
b=s.index('// Port source: zeros3-z3/snappyz3/fragment.go',a)
q=s[a:b]
q=q.replace(o,n)
k='''			for c.gp < len(c.grp) {'''
assert q.count(k)==1
q=q.replace(k,'''
           // The matching group is loaded and verified as usual. Fixed-record
           // parsers accept exactly one complete record of this width.
           if width>0 && item>=base && item-base < uint64(len(c.grp)/width) {
               c.gp=int(item-base)*width
               return 0,nil
           }
'''+k,1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])

from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1212/src/zeros3.go').read_text().replace('ma1212','ma1218')
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('compact:=ma1218Mode.Load()', 'mode:=ma1218Mode.Load();compact:=mode&1!=0')
one('if compact{ri.starts[int(count)]=at}\n return ri,nil', '''if compact{ri.starts[int(count)]=at}
 if mode&2!=0{ri.bytes=ma1218Retained(ri)}
 return ri,nil''')
one('if ri := c.m[k]; ri != nil {\n\t\tif i := slices.Index(c.order, k);', '''if ri := c.m[k]; ri != nil {
   ma1218Hits.Add(1)
		if i := slices.Index(c.order, k);''')
one('buf := make([]byte, b.side.ReadIndexBytes)', 'ma1218Loads.Add(1)\n\tbuf := make([]byte, b.side.ReadIndexBytes)')
(p/'src/zeros3.go').write_text(s)

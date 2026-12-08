from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
pairs=[
 ('var poolRead676 bool // experiment switch\n',''),
 ('var poolPlan670 bool // test-only A/A and pooled selection\n',''),
 ('''\tif !poolRead676 {
\t\treturn io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(payload)), rgPlanCacheEntry+1))
\t}
''',''),
 ('''\tif !poolPlan670 {
\t\tw, _ := flate.NewWriter(&z, flate.BestSpeed)
\t\tw.Write(raw)
\t\tw.Close()
\t\treturn z.Bytes()
\t}
''',''),
]
for a,b in pairs:
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
for a,b in [
 ('readPlanPayload676','rgPlanInflate'),('planInflators676','rgPlanInflatorPool'),
 ('planInflator676','rgPlanInflator'),('planDeflate670','rgPlanDeflate'),
 ('planDeflators670','rgPlanDeflatorPool'),('planDeflater670','rgPlanDeflator')
]:s=s.replace(a,b)
a='func (p *rgPlanDeflator) Write(b []byte) (int, error) { return p.dst.Write(b) }'
assert s.count(a)==1
s=s.replace(a,'''func (p *rgPlanDeflator) Write(b []byte) (int,error) {
    if p.dst==nil {return 0,io.ErrClosedPipe}
    return p.dst.Write(b)
}''')
Path(argv[2]).write_text(s)

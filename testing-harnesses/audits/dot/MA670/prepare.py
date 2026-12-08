from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
assert s.count('var z bytes.Buffer\n\tzw, _ := flate.NewWriter(&z, flate.BestSpeed)\n\tzw.Write(raw)\n\tzw.Close()\n\tpayload := z.Bytes()')==1
s=s.replace('var z bytes.Buffer\n\tzw, _ := flate.NewWriter(&z, flate.BestSpeed)\n\tzw.Write(raw)\n\tzw.Close()\n\tpayload := z.Bytes()','payload := planDeflate670(raw)')
i=s.index('// put writes an entry without fsync')
s=s[:i]+'''// The plan-cache writer uses a detachable destination so no payload is
// retained solely by a pooled encoder.
var poolPlan670 bool // test-only A/A and pooled selection
type planDeflater670 struct {
    dst io.Writer
    w *flate.Writer
}
func (p *planDeflater670) Write(b []byte)(int,error) {return p.dst.Write(b)}
var planDeflators670=sync.Pool{New:func() any {
    p:=&planDeflater670{dst:io.Discard}
    p.w,_=flate.NewWriter(p,flate.BestSpeed)
    return p
}}
func planDeflate670(raw []byte) []byte {
    var z bytes.Buffer
    if !poolPlan670 {
        w,_:=flate.NewWriter(&z,flate.BestSpeed)
        w.Write(raw)
        w.Close()
        return z.Bytes()
    }
    p:=planDeflators670.Get().(*planDeflater670)
    p.dst=&z
    p.w.Reset(p)
    p.w.Write(raw)
    p.w.Close()
    p.dst=io.Discard
    planDeflators670.Put(p)
    return z.Bytes()
}

'''+s[i:]
Path(argv[2]).write_text(s)

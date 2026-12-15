from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3461/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
x='type authMigrator struct {'
assert s.count(x)==1
s=s.replace(x,x+'\n    ma3470PricingWriter *packCompressor')
i=s.index('func (m *authMigrator) bestDelta(')
j=s.index('func (m *authMigrator) process(i int, o *authObj)')
k=s.index('\nfunc ',j+6)
v=s[i:k]
p='newCompressor(!pol.PriceCurrentStorage)'
assert v.count(p)==2
v=v.replace(p,'m.ma3470PricingCodec()')
helper='''var ma3470ReusePricing atomic.Bool
var ma3470Constructions atomic.Int64

func (m *authMigrator) ma3470PricingCodec()*packCompressor{
    if m.pol.PriceCurrentStorage{return nil}
    if !ma3470ReusePricing.Load(){
        ma3470Constructions.Add(1)
        return newPackCompressor()
    }
    if m.ma3470PricingWriter==nil{
        ma3470Constructions.Add(1)
        m.ma3470PricingWriter=newPackCompressor()
    }
    return m.ma3470PricingWriter
}

'''
b.write_text(s[:i]+helper+v+s[k:])

from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3461/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func (m *authMigrator) deltaAddedBytes(')
j=s.index('\n// source returns',i)
k=s.index('func (m *authMigrator) process(i int, o *authObj)')
n=s.index('\nfunc ',k+6)
p='data, _ := comp.encode(piece)\n\t\t\tadded += int64(len(data)) + packRecordBytes'
old='newCompressor(!pol.PriceCurrentStorage)'
v=s[i:j];u=s[j:n]
assert v.count(p)==1 and v.count(old)==1 and u.count(old)==1
v=v.replace(p,'''if ma3481PriceOnly.Load() && !m.pol.PriceCurrentStorage {
				added += packPriceLen(piece) + packRecordBytes
			} else {
				data, _ := comp.encode(piece)
				added += int64(len(data)) + packRecordBytes
			}''')
v=v.replace(old,'m.ma3481PricingCodec()');u=u.replace(old,'m.ma3481PricingCodec()')
helpers='''var ma3481PriceOnly atomic.Bool
var ma3481Constructions atomic.Int64
func(m *authMigrator) ma3481PricingCodec() *packCompressor {
	if m.pol.PriceCurrentStorage || ma3481PriceOnly.Load() { return nil }
	ma3481Constructions.Add(1)
	return newPackCompressor()
}

'''
b.write_text(s[:i]+helpers+v+u+s[n:])

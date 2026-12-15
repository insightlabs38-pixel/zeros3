from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3481/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
a='type authMigrator struct {'
q='var ma3481PriceOnly atomic.Bool'
f='''	ma3481Constructions.Add(1)
	return newPackCompressor()
}'''
assert s.count(a)==s.count(q)==s.count(f)==1
s=s.replace(a,a+'\n    ma3492PricingCodec *packCompressor',1).replace(q,q+'\nvar ma3492Reuse atomic.Bool',1)
s=s.replace(f,'''	if ma3492Reuse.Load() {
		if m.ma3492PricingCodec == nil {
			ma3481Constructions.Add(1)
			m.ma3492PricingCodec=newPackCompressor()
		}
		return m.ma3492PricingCodec
	}
'''+f,1)
b.write_text(s)

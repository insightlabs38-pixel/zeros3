from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
r=(p.parent/'ma1055/receipt_test.go').read_text()
a=r.index('func ma1055Scores')
b=r.index('func ma1055Reference',a)
h=r[a:b].replace('ma1055Scores','ncNumcore_nrcScores').replace('ma1055Cfgs','[...]ncNumcore_nrcCfg{{true,1},{false,1},{true,4},{false,4}}')
a=s.index('// NRCEncode codes residual')
s=s[:a]+h+'\n'+s[a:]
o='''	for _, c := range []ncNumcore_nrcCfg{{true, 1}, {false, 1}, {true, 4}, {false, 4}} {
		if e := ncNumcore_nrcEstimate(c, w, resid, er, n); e < bestE {
			best, bestE = c, e
		}
	}'''
n='''	// Sum the same histograms in the original order so that roundoff
	// cannot change which configuration wins.
	cfgs := [...]ncNumcore_nrcCfg{{true, 1}, {false, 1}, {true, 4}, {false, 4}}
	for i, e := range ncNumcore_nrcScores(w, resid, er, n) {
		if e < bestE {
			best, bestE = cfgs[i], e
		}
	}'''
assert s.count(o)==1
a=s.index('func ncNumcoreNRCEncode(');b=s.index('\n}\n',a)+3
old=s[a:b]
s=s.replace(o,n,1)
variants=(p.parent/'ma1055/src/ma1055_variants_test.go').read_text()
for name,modified in [('ncNumcore_nrcEncodeCfg','ma1055Cfg'),('ncNumcoreNRCDecode','ma1055Decode')]:
 a=s.index(f'func {name}(');b=s.index('\n}\n',a)+3
 old+='\n'+s[a:b]
 a0=variants.index('func '+modified+'(');b0=variants.index('\n}\n',a0)+3
 s=s[:a]+variants[a0:b0].replace(modified+'(',name+'(',1)+s[b:]
(p/'src'/'zeros3.go').write_text(s)
for name,modified in [('ncNumcoreNRCEncode','ma1057BeforeEncode'),('ncNumcore_nrcEncodeCfg','ma1057BeforeCfg'),('ncNumcoreNRCDecode','ma1057BeforeDecode')]:
 old=old.replace(name+'(',modified+'(')
(p/'src'/'ma1057_ref_test.go').write_text('package main\nimport("encoding/binary";"math")\n'+old)
a=r.index('func ma1055Synth');b=r.index('func TestMA1055Exact',a)
test=r[a:b].replace('ma1055Synth','ma1057Synth')
a=r.index('func TestMA1055Exact');b=r.index('var ma1055Tmp',a)
q=r[a:b].replace('TestMA1055Exact','TestMA1057Exact').replace('ma1055Scores','ncNumcore_nrcScores').replace('ma1055Synth','ma1057Synth')
q=q.replace('for _,m:=range []int{0,1,2,3}', 'for _,m:=range []int{0}')
q=q.replace('want:=ncNumcoreNRCEncode(d,r,p)','want:=ma1057BeforeEncode(d,r,p)')
q=q.replace('ma1055Reference(d,r,p,m)','ncNumcoreNRCEncode(d,r,p)').replace('ma1055Decode(d,z,p,n)','ncNumcoreNRCDecode(d,z,p,n)')
q=q.replace('ma1055Cfgs','[...]ncNumcore_nrcCfg{{true,1},{false,1},{true,4},{false,4}}')
(p/'src'/'ma1057_test.go').write_text('package main\nimport("testing";"bytes";"math";"math/rand")\n'+test+q)
(p/'src'/'ma1057_checkpoint_test.go').write_text((p.parent/'ma1055/src/ma1055_checkpoint_test.go').read_text())

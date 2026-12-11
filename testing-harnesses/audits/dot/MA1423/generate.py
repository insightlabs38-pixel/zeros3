from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
a=s.index('func (r *rawSampler) saving(')
b=s.index('// benefit is',a)
t=s[a:b]
i=t.index('ends := make(')
assert t.count('return sum / float64(n), nil')==1
definition='func ma1423Estimate(r *rawSampler,u packUsage,limit int64,es []packEntry)(float64,error){\n'
(p/'src/ma1423_estimate_test.go').write_text('package main\nimport ("slices"; "math/rand/v2")\n\n'+definition+t[i:])

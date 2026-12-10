from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
v=(p.parent/'ma1034/src/ma1034_variants_test.go').read_text()
a=s.index('func (x *rsIndex) rank(');b=s.index('\n}\n',a)+3
old=s[a:b]
a0=v.index('func (x *rsIndex) rankMA1034(')
f=v[a0:]
f=f.replace('rankMA1034(mode int, v int32,','rank(v int32,',1)
a1=f.index('\t\tvar ps []int32')
b1=f.index('\n\t\tpl[i]',a1)
f=f[:a1]+'\t\tps := x.postings(f.h)'+f[b1:]
assert f.count('mode&1 == 0 || k < 1 || len(m) <= k*2')==1
f=f.replace('mode&1 == 0 || k < 1 || len(m) <= k*2','k < 1 || len(m) < 128 || len(m)/2 <= k',1)
f=f.replace('''	var out []rsCand
	if mode&2 == 0 {''','''	var out []rsCand
	// Candidate-centric binary search is preferable for ubiquitous postings.
	// Only invert when the short lists avoid at least half of the lookups.
	invert := false
	if len(short) >= 8 && len(tf) >= 64 {
		avoided := 0
		for _, ps := range pl {
			avoided += max(0, len(short)-2*len(ps))
		}
		invert = avoided >= len(short)*len(tf)/2
	}
	if !invert {''',1)
m=f.index('\t\tvar shared []uint64')
n=f.index('\n\t\tset :=',m)
f=f[:m]+f[n+1:]
m=f.index('\t\t\t\tif shared != nil')
n=f.index('\n\t\t\t}',m)
f=f[:m]+'\t\t\t\tc.bits=make([]uint64,words)'+f[n:]
f=f.replace('if len(ps) < len(short) {','if len(ps) < (len(short)+1)/2 {',1)
assert 'mode' not in f and 'if !invert' in f
clean=s.replace(old,f,1)
(p/'clean.go.txt').write_text(clean)
f=f.replace('[]rsCand {','''[]rsCand {
 ma1036RankCalls.Add(1)
 if ma1036Stock.Load() {return x.ma1036OldRank(v,size,ok,extra,share)}
''',1).replace('if !invert {','if invert { ma1036Inversions.Add(1) }\n if !invert {')
(p/'src'/'zeros3.go').write_text(s.replace(old,f,1))
(p/'src'/'ma1036_ref_test.go').write_text('package main\nimport ("slices";"cmp")\n'+old.replace('rank(','ma1036OldRank(',1))

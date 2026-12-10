from pathlib import Path
import re
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
def fn(name):
 a=re.search(r'^func (?:\([^\n]*?\) )?'+name+r'\(',s,re.M).start()
 b=s.index('\n}\n',a)+3
 return s[a:b]
tab='''var ma1032Table16 = func() (t [256]uint64) {
 for i,x:=range dwDcore_bzT {t[i]=bits.RotateLeft64(x,16)}
 return
}()
func ma1032Roll(h uint64,out,in byte,w int) uint64 {
 if w==16 {
  return bits.RotateLeft64(h,1)^ma1032Table16[out]^dwDcore_bzT[in]
 }
 return dwDcore_rollNext(h,out,in,w)
}
'''
build=fn('dwDcoreBuildIndexInto')
old='''	sizes := make([]int64, len(bases))
	for i, b := range bases {
		sizes[i] = int64(len(b))
	}
	starts, total, err := dwDcore_layout(sizes)
	if err != nil {
		return nil, err
	}'''
new='''	starts := make([]int64, len(bases))
	var total int64
	for i,b:=range bases {
		n:=int64(len(b))
		if n>dwDcore_maxTotal-total {return nil,dwDcoreErrTooLarge}
		starts[i]=total
		total+=n
	}'''
assert build.count(old)==1
out=[tab]
for name in ['indexBase','MatchLocal','dwDcoreBuildWIndex','matchWindow']:
 f=fn(name)
 assert f.count('dwDcore_rollNext(')==1
 out.append(f.replace(name+'(',name+'MA1032Roll(',1).replace('dwDcore_rollNext(','ma1032Roll('))
roll=build.replace('dwDcoreBuildIndexInto(','ma1032BuildRoll(',1).replace('x.indexBase(','x.indexBaseMA1032Roll(')
out.append(roll)
out.append(build.replace('dwDcoreBuildIndexInto(','ma1032BuildLayout(',1).replace(old,new))
out.append(roll.replace('ma1032BuildRoll(','ma1032BuildBoth(',1).replace(old,new))
f=fn('MatchLocal'); needle='if len(t) >= w && len(x.table) > 0 {'
assert needle in f
out.append(f.replace('MatchLocal(','MatchLocalMA1032Guard(',1).replace(needle,'if len(t) >= w && x.Anchors > 0 {'))
f=fn('matchWindow'); needle='if len(t) >= w {'
assert f.count(needle)==1
out.append(f.replace('matchWindow(','matchWindowMA1032Guard(',1).replace(needle,'if len(t) >= w && x.Anchors > 0 {'))
(p/'src'/'ma1032_variants_test.go').write_text('package main\nimport ("io";"sync";"sync/atomic";"math/bits";"crypto/sha256")\n'+'\n'.join(out))

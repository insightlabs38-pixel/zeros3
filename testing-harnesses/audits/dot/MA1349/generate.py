from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(p/'src/zeros3.go').read_text()
a=s.index('func (r *rawSampler) saving(')
b=s.index('// benefit is',a)
indexed=s[a:b].replace(') saving(',') ma1349Indexed(',1)
tail_start=indexed.index('\tgot := map')
i=indexed.index('\trng :=',tail_start)
rng=indexed[i:indexed.index('\tfor _, k :=',i)]
t=indexed.index('\t\tf, ok := got[i]',i)
loop=indexed[tail_start:i]+'''  for seq,k:=range rawSampleOrder {
    i,e:=entry(seq,k)
'''+indexed[t:]
loop=loop.replace('\t\t\te := es[i]\n','',1)
indexed=indexed[:tail_start]+rng+'''return r.ma1349Probe(u,limit,func(_ int,k uint8)(int,packEntry){
    lo,hi:=int64(k)*total/rawSampleStrata,(int64(k)+1)*total/rawSampleStrata
    at:=lo+rng.Int64N(max(1,hi-lo))
    i,_:=slices.BinarySearch(ends,at+1)
    return i, es[i]
 })
}
'''
src=(q/'ma1343/src/ma1343_trial_linux_test.go').read_text()
a=src.index('func (r *rawSampler) ma1343OnePassSaving')
one=src[a:]
one=one.replace('ma1343OnePassSaving','ma1349BaselineDense').replace('(float64, int, error)','(float64, error)',1)
one=one.replace('return 0, 0,','return 0,').replace('return 0, 1,','return 0,').replace('return 0, passes,','return 0,').replace('return sum / float64(n), passes, nil','return sum / float64(n), nil')
one=one.replace('\tpasses := 1\n','').replace('x, e := r.saving(u, limit)\n\t\treturn x, passes, e','return r.saving(u, limit)')
assert 'passes' not in one
a=one.index('\tgot := map')
dense=one[:a].replace('ma1349BaselineDense','ma1349Dense',1)+'''return r.ma1349Probe(u,limit,func(seq int,_ uint8)(int,packEntry){
  return samples[seq].i,samples[seq].e
 })
}
'''
probe='func(r *rawSampler)ma1349Probe(u packUsage,limit int64,entry func(int,uint8)(int,packEntry))(float64,error){\n'+loop
(p/'src/ma1349_trial_linux_test.go').write_text('package main\nimport("bufio";"cmp";"encoding/hex";"fmt";"math/rand/v2";"path/filepath";"slices")\n'+one+indexed+dense+probe)
t=(q/'ma1334/src/ma1334_rank_linux_test.go').read_text().replace('MA1334ExactSampleRanks','MA1349SharedRawProbe').replace('MA1334 n=','MA1349 n=')
t=t.replace('var f [2]','var f [4]').replace('var used [2]','var used [4]').replace('var errS [2]','var errS [4]').replace('for i := range 2 {','for i := range 4 {').replace('(pair + i) % 2','(pair + i) % 4')
a='f[mode], e = r.ma1334RankSaving(u, limit)'
t=t.replace(a,'''switch mode{
case 1:f[mode],e=r.ma1349Indexed(u,limit)
case 2:f[mode],e=r.ma1349BaselineDense(u,limit)
case 3:f[mode],e=r.ma1349Dense(u,limit)
}''')
a='if f[0] != f[1] || used[0] != used[1] || errS[0] != errS[1] {\n\t\t\t\t\t\tt.Fatal("sample comparison changed", f, used, errS)\n\t\t\t\t\t}'
assert t.count(a)==1
t=t.replace(a,'''for mode:=1;mode<4;mode++ {
 if f[0]!=f[mode]||used[0]!=used[mode]||errS[0]!=errS[mode]{t.Fatal("sample comparison changed",f,used,errS)}
}''')
(p/'src/ma1349_rank_linux_test.go').write_text(t)

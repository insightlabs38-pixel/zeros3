from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
base=(q/'ma1336/src/ma1336_trial_linux_test.go').read_text().replace('ma1336StreamSaving','ma1343StreamSaving')
i=base.index('func (r *rawSampler) ma1343StreamSaving')
one=base[i:].replace('ma1343StreamSaving','ma1343OnePassSaving',1)
i=one.index('var seen packDigestSet')
j=one.index('br := bufio.NewReaderSize',i)
one=one[:j]+'var digests [][32]byte\n'+one[j:]
a='func(n uint64) { seen.reset(n) }'
assert one.count(a)==1
one=one.replace(a,'func(n uint64){seen.reset(n);digests=make([][32]byte,0,n)}')
a='seen.add(&row.sha)'
assert one.count(a)==1
one=one.replace(a,a+'\n digests=append(digests,row.sha)')
i=one.index('\tif seen.hits != 0')
j=one.index('\n\tid :=',i)
one=one[:i]+''' if e:=seen.check(len(digests),func(i int)*[32]byte{return &digests[i]});e!=nil{return 0,passes,e}
'''+one[j:]
(p/'src/ma1343_trial_linux_test.go').write_text(base+'\n'+one)
x=(q/'ma1336/src/ma1336_rank_linux_test.go').read_text().replace('ma1336','ma1343').replace('MA1336','MA1343').replace('StreamSampleRanks','IndexOnePass')
x=x.replace('var f [2]','var f [3]').replace('var used [2]','var used [3]').replace('var errS [2]','var errS [3]')
x=x.replace('for i := range 2 {','for i := range 3 {').replace('(pair + i) % 2','(pair + i) % 3')
a='} else {\n\t\t\t\t\t\t\t\tf[mode], scans, e = r.ma1343StreamSaving(u, limit)\n\t\t\t\t\t\t\t}'
assert x.count(a)==1
x=x.replace(a,'''} else if mode==1{
 f[mode],scans,e=r.ma1343StreamSaving(u,limit)
 }else{ f[mode],scans,e=r.ma1343OnePassSaving(u,limit)}''')
a='if f[0] != f[1] || used[0] != used[1] || errS[0] != errS[1] {'
assert x.count(a)==1
x=x.replace(a,'if f[0]!=f[1]||f[0]!=f[2]||used[0]!=used[1]||used[0]!=used[2]||errS[0]!=errS[1]||errS[0]!=errS[2]{')
(p/'src/ma1343_rank_linux_test.go').write_text(x)

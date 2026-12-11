from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(p/'src/zeros3.go').read_text()
i=s.index('func (r *rawSampler) saving(')
j=s.index('// benefit is',i)
f=s[i:j].replace(') saving(',') ma1347PrimarySaving(',1)
a='ends := make([]int64, len(es))'
assert f.count(a)==1
f=f.replace(a,'''// If the immutable physical index contains extra live copies,
    // match the population used by gainOf before choosing ranks.
    if len(es)!=u.LiveRecords {
      es=slices.DeleteFunc(es,func(e packEntry)bool{
         loc,ok:=r.st.lookup(e.sha)
         return !ok||loc.pack!=u.idx
      })
      if len(es)!=u.LiveRecords{return r.saving(u,limit)}
    }
    '''+a)
a='if total == 0 {'
f=f.replace(a,'''if total!=u.LiveLogicalBytes{return r.saving(u,limit)}
    '''+a,1)
(p/'src/ma1347_trial_linux_test.go').write_text('package main\nimport("math/rand/v2";"slices")\n'+f)
t=(q/'ma1346/src/ma1346_primary_price_linux_test.go').read_text()
t=t.replace('TestMA1346PrimaryCompressionPrice','TestMA1347PrimaryAlignedProbe').replace('MA1346 lane=','MA1347 lane=')
a='frac, e := r.saving(u, rawPassSampleBytes)\n\t\t\t\tmustOK(t, e)'
assert a in t
t=t.replace(a,a+'''
                candidate:=newRawSampler(st,live,0)
                corrected,e:=candidate.ma1347PrimarySaving(u,rawPassSampleBytes)
                mustOK(t,e)
                defer candidate.close()
''')
a='float64(truth) >= thresh)'
assert a in t
t=t.replace(a,'float64(truth) >= thresh,u.gainOf(corrected),candidate.read,float64(u.gainOf(corrected))>=thresh)')
t=t.replace('all_primary=%t"', 'all_primary=%t corrected=%d new_sampled=%d new_prediction=%t"')
(p/'src/ma1347_primary_price_linux_test.go').write_text(t)

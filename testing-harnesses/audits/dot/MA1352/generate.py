from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1345/src/zeros3.go').read_text()
a=s.index('func (r *rawSampler) savingDenseRaw')
z=s.index('// benefit is',a)
v=s[a:z]
assert v.count('r.savingIndexed(u, limit)')==1
v=v.replace('r.savingIndexed(u, limit)','r.savingIndexed(u, limit, false)')
a1='func (r *rawSampler) savingIndexed(u packUsage, limit int64) (float64, error) {'
assert v.count(a1)==1
v=v.replace(a1,'''// savingRepackPrimary estimates ordinary repack savings, where
// a verified alternate copy outside the source need not be carried.
func (r *rawSampler) savingRepackPrimary(u packUsage,limit int64)(float64,error){
    if denseRawSampleEligible(u){return r.savingDenseRaw(u,limit)}
    return r.savingIndexed(u,limit,true)
}

func (r *rawSampler) savingIndexed(u packUsage, limit int64, primary bool) (float64, error) {''')
a1='ends := make([]int64, len(es))'
assert v.count(a1)==1
v=v.replace(a1,'''if primary && len(es)!=u.LiveRecords{
   es=slices.DeleteFunc(es,func(e packEntry)bool{
     loc,ok:=r.st.lookup(e.sha)
     return !ok||loc.pack!=u.idx
   })
   if len(es)!=u.LiveRecords{return r.savingIndexed(u,limit,false)}
 }
 '''+a1)
a1='if total == 0 {'
assert v.count(a1)==1
v=v.replace(a1,'if primary&&total!=u.LiveLogicalBytes{return r.savingIndexed(u,limit,false)}\n '+a1)
s=s[:a]+v+s[z:]
# The original sampler remains the online/placement path and general
# recompression screen. Only ordinary raw-benefit selection is touched.
s=s.replace('return r.savingIndexed(u, limit)\n}', 'return r.savingIndexed(u, limit, false)\n}',1)
a=s.index('func (s *Store) selectRawGain(');z=s.index('\n}',a)+2
v=s[a:z]; assert v.count('r.saving(u, math.MaxInt64)')==1
s=s[:a]+v.replace('r.saving(u, math.MaxInt64)','r.savingRepackPrimary(u, math.MaxInt64)')+s[z:]
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1348/src/ma1348_primary_price_linux_test.go').read_text().replace('TestMA1348PrimaryCarryHoldout','TestMA1352RepackPrimaryScope').replace('MA1348 lane=','MA1352 lane=')
t=t.replace('new.ma1347PrimarySaving(u, rawPassSampleBytes)','new.savingRepackPrimary(u, rawPassSampleBytes)')
a='if picked != (float64(u.gainOf(fa)) >= threshold) {'
assert t.count(a)==1
t=t.replace(a,'if picked != (float64(u.gainOf(fb)) >= threshold) {')
a='var effect RepackResult'
assert t.count(a)==1
t=t.replace(a,'''var online MaintReport
    onlineKeep:=s.maintScreenRaw(s.packSnap(),live,[]packUsage{u},0,&online)
    if (len(onlineKeep)>0)!=(float64(u.gainOf(fa))>=threshold){t.Fatal("changed online estimator")}
    var effect RepackResult''')
(p/'src/ma1352_test.go').write_text(t)

from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'recovery-df7172/src/zeros3.go').read_text()
f=(q/'ma1343/src/ma1343_trial_linux_test.go').read_text()
i=f.index('func (r *rawSampler) ma1343OnePassSaving')
body=f[i:].replace('ma1343OnePassSaving','savingDenseRaw',1).replace('(float64, int, error)','(float64, error)',1)
body=body.replace('return 0, 0,','return 0,').replace('return 0, 1,','return 0,').replace('return 0, passes,','return 0,').replace('return sum / float64(n), passes, nil','return sum / float64(n), nil')
body=body.replace('\tpasses := 1\n','').replace('x, e := r.saving(u, limit)\n\t\treturn x, passes, e','return r.savingIndexed(u, limit)')
assert 'passes' not in body
old='func (r *rawSampler) saving(u packUsage, limit int64) (float64, error) {'
interface='''// Dense fully live packs can use verified usage for sample ranks.
func denseRawSampleEligible(u packUsage) bool {
    return u.rawCandidate() && u.Records>=2048 && u.LiveRecords==u.Records
}

func (r *rawSampler) saving(u packUsage,limit int64)(float64,error) {
    if denseRawSampleEligible(u){ return r.savingDenseRaw(u,limit) }
    return r.savingIndexed(u,limit)
}

'''
assert s.count(old)==1
desc_start=s.index('// saving estimates the saved fraction')
desc_end=s.index(old,desc_start)
desc=s[desc_start:desc_end]
s=s[:desc_start]+s[desc_end:]
interface=interface.replace('func (r *rawSampler) saving(',desc+'func (r *rawSampler) saving(',1)
s=s.replace(old,interface+body+'\n'+old.replace(' saving(', ' savingIndexed('))
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1341/src/ma1341_rank_linux_test.go').read_text().replace('MA1341StoreRawSampling','MA1345DenseSamplerExact').replace('MA1341 lane=','MA1345 lane=').replace('r.saving(u,','r.savingIndexed(u,').replace('f, _, e = r.ma1336StreamSaving(u,','f, e = r.saving(u,')
t=t.replace('u.rawCandidate() && u.LiveRecords == u.Records && u.Records >= 2048','denseRawSampleEligible(u)')
(p/'src/ma1345_test.go').write_text(t)

from pathlib import Path
import sys
source,inter,out,ref=map(Path,sys.argv[1:])
s=inter.read_text()
needle='func (r *rawSampler) savingOf(u packUsage, es []packEntry, limit int64) (float64, error) {'
assert s.count(needle)==1
s=s.replace(needle,needle+'''
    if ma4198LargeLiveRaw(u) {
        return r.ma4198SavingOf(u,es,limit)
    }
''')
s=s.replace('ma4170SavingOf','ma4198SavingOf').replace('ma4170Picks','repackRawSampleCoordinates')
i=s.index('func (r *rawSampler) ma4198SavingOf(')
s=s[:i]+'''
func ma4198LargeLiveRaw(u packUsage) bool {
    // Open segments do not report sealed-record inventory.
    return u.Records >= 16384 && u.LiveRecords == u.Records && u.CompressedRecs == 0
}
'''+s[i:]
out.write_text(s)
base=source.read_text()
i=base.index(needle)
j=base.index('// benefit is u\'s expected',i)
ref.write_text('package main\nimport ("slices"; "math/rand/v2")\n'+base[i:j].replace('savingOf(u','ma4198IncumbentSaving(u',1))

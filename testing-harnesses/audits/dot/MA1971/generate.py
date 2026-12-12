from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) planBundleSnapshotFrame(')
b=s.index('// writeBundleManifestRecords',a)
v=s[a:b]
old='''if sp.plan, err = planBundleChunks(sp.plan); err != nil {
		return sp, err
	}'''
assert v.count(old)==1
v=v.replace(old,old+'''
 sp.plan=ownedBundleSnapshotPlan(sp.plan)''',1)
helper='''
// A base and target share one export lifetime. Drop a large
// occurrence array when it has collapsed to a much smaller
// verified inventory, without growing normal unique plans.
func ownedBundleSnapshotPlan(plan []bundleChunkDesc) []bundleChunkDesc{
 if cap(plan)>=1<<16&&len(plan)<=cap(plan)/4{
  out:=make([]bundleChunkDesc,len(plan))
  copy(out,plan)
  return out
 }
 return plan
}

'''
p.write_text(s[:b]+helper+s[b:])
p.write_text(s[:a]+v+helper+s[b:])

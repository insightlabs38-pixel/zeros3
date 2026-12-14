from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) planBundleSnapshotFrame(")
b=s.index("// writeBundleManifestRecords",a)
p=s.index("func (s *Store) ma3003CompactBundlePlan(",a)
q=s[p:b]
q=q.replace("ma3003CompactBundlePlan","planBundleSnapshotFrame",1)
old='''		if ma3006Binary.Load() {
			if err := s.ma3006ReadPlanRows(r, &h, &builder); err != nil {
				return sp, err
			}
			continue
		}
		_, m, err := s.readBundleManifest(r)
		if err != nil {
			return sp, err
		}
		if err = builder.appendManifest(m); err != nil {
			return sp, err
		}'''
assert q.count(old)==1
q=q.replace(old,'''		if err := s.ma3006ReadPlanRows(r, &h, &builder); err != nil {
			return sp, err
		}''')
old="var ma3006Binary atomic.Bool\n\n"
assert q.count(old)==1
q=q.replace(old,"",1)
q=q.replace("ma3006ReadPlanRows","readBundlePlanRows").replace("ma3003PlanRows","bundlePlanRows")
q=q.replace("ma3005UseMap(p.rows, ma3005BitSample.Load())","bundlePlanDuplicatePrefix(p.rows)").replace("\t\t\tma3003Chosen.Add(1)\n","",1)
i=q.index("func ma3005UseMap(")
j=q.index("\tvar seen [2048]uint64",i)
q=q[:i]+'''// bundlePlanDuplicatePrefix is a bounded, one-time performance witness.
 // Full digest and length equality, never this map, decides whether a row
 // can be skipped; the final plan retains canonical sorting and validation.
func bundlePlanDuplicatePrefix(rows []bundleChunkDesc) bool {
'''+q[j:]
assert all(x not in q for x in ("ma3003","ma3005","ma3006"))
Path(sys.argv[2]).write_text(s[:a]+q+s[b:])

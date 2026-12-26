from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
a='''		if !abandoned {
			builtCDCRefs := m.groupCDCRefs(built)
			builtBound := int64(float64(m.groupReclaimable(built, builtCDCRefs)) * (1 - m.pol.MinSaving))'''
b='''		var builtCDC int64
		if !abandoned {
			// All reclaimable prices were memoized before building; construction
			// only fills absent entries, and refs and the member manifests have
			// not changed. A complete group has the same reference union.
			builtCDCRefs := allCDCRefs
			builtCDC = cdc
			if len(built) != len(members) {
				builtCDCRefs = m.groupCDCRefs(built)
				builtCDC = m.groupReclaimable(built,builtCDCRefs)
			}
			builtBound := int64(float64(builtCDC) * (1 - m.pol.MinSaving))'''
assert s.count(a)==1
s=s.replace(a,b)
a='info.CDCBytes = m.groupReclaimable(built, m.groupCDCRefs(built))'
assert s.count(a)==1
s=s.replace(a,'info.CDCBytes = builtCDC')
Path(sys.argv[2]).write_text(s)
subprocess.run(['gofmt','-w',sys.argv[2]],check=True)

from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
start=s.index('func planNativeReplWindow(')
end=s.index('// runNativeReplWindow',start)
m=s[start:end]
a='''	if srcInfo.NativeSourceRosters && len(source) > 1 {
		for i := range source {
			source[i].WantRoster = true
		}'''
b='''	const minRosterObjectBytes = 1 << 20
	large := 0
	if srcInfo.NativeSourceRosters {
		for _, row := range w.objects {
			if row.Size >= minRosterObjectBytes {
				large++
			}
		}
	}
	if large > 1 {
		for i := range source {
			source[i].WantRoster = w.objects[i].Size >= minRosterObjectBytes
		}'''
assert m.count(a)==1
Path(sys.argv[2]).write_text(s[:start]+m.replace(a,b)+s[end:])

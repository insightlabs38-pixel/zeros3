from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
sig='func (s *Store) scanSnapshotsWithPages(notePage func([32]byte)) (valid []snapshotDescriptorV1, issues []VerifyIssue) {'
assert s.count(sig)==1
a=s.index(sig);b=s.index('\ntype snapshotPagesGCReport',a)
f=s[a:b]
f=f.replace(sig,'''var ma2499LowMemory bool
var ma2499Observe func([]snapshotDescriptorV1)

func (s *Store) scanSnapshotsWithPages(notePage func([32]byte)) ([]snapshotDescriptorV1, []VerifyIssue) {
	return s.scanSnapshotPagesMode(notePage,true)
}

func (s *Store) scanSnapshotPagesMode(notePage func([32]byte), keep bool) (valid []snapshotDescriptorV1, issues []VerifyIssue) {''')
x='''valid = append(valid, d)
	}
	sort.Slice(valid, func(i, j int) bool { return valid[i].SnapshotID < valid[j].SnapshotID })'''
assert f.count(x)==1
f=f.replace(x,'''if keep{valid = append(valid, d)}
	}
	if keep{sort.Slice(valid, func(i, j int) bool { return valid[i].SnapshotID < valid[j].SnapshotID })}
	if ma2499Observe!=nil{ma2499Observe(valid)}''')
s=s[:a]+f+s[b:]
x='_, issues := s.scanSnapshotsWithPages(func(digest [32]byte) { live[digest] = struct{}{} })'
assert s.count(x)==1
p.write_text(s.replace(x,'_, issues := s.scanSnapshotPagesMode(func(digest [32]byte) { live[digest] = struct{}{} }, !ma2499LowMemory)'))

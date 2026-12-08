from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a='''func (r *remoteStore) snapshot() RemoteStatsSnapshot {
	s := &r.stats'''
b='''func (r *remoteStore) snapshot() RemoteStatsSnapshot {
	return r.snapshotDisk644(true)
}

func (r *remoteStore) snapshotDisk644(account bool) RemoteStatsSnapshot {
	s := &r.stats'''
assert s.count(a)==1
s=s.replace(a,b)
a="""	r.mu.Unlock()
	return RemoteStatsSnapshot{Gets:"""
b="""	r.mu.Unlock()
	snap := RemoteStatsSnapshot{Gets:"""
assert s.count(a)==1
s=s.replace(a,b)
a="""DiskBytes: r.disk.bytes()}
}"""
b="""}
	if account {
		snap.DiskBytes = r.disk.bytes()
	}
	return snap
}"""
assert s.count(a)==1
s=s.replace(a,b)
a='''	online   bool
}

// DefaultRemoteOffloadOptions'''
b='''	online   bool
	reportOnce644 bool // audit-only trial, only ordinary online report timing
}

// DefaultRemoteOffloadOptions'''
assert s.count(a)==1
s=s.replace(a,b)
a='''func (s *Store) remoteOffload(opt RemoteOffloadOptions) (RemoteOffloadReport, error) {
	rep := RemoteOffloadReport{DryRun: !opt.Apply}'''
b='''func (s *Store) remoteOffload(opt RemoteOffloadOptions) (rep RemoteOffloadReport, err error) {
	rep = RemoteOffloadReport{DryRun: !opt.Apply}'''
assert s.count(a)==1
s=s.replace(a,b)
a='''	before := rs.snapshot()
	for _, g := range groups {'''
b='''	before := rs.snapshot()
	reportOnce := opt.online && opt.reportOnce644 && rs.disk != nil
	reported := false
	if reportOnce {
		// Keep budget enforcement on the native cache write path. Only
		// this report's absolute disk usage can be deferred.
		defer func() {
			if reported {
				rep.Remote.DiskBytes = rs.disk.bytes()
			}
		}()
	}
	for _, g := range groups {'''
assert s.count(a)==1
s=s.replace(a,b)
a='''		rep.Remote = remoteStatsDelta(rs.snapshot(), before)
		if err != nil {'''
b='''		rep.Remote = remoteStatsDelta(rs.snapshotDisk644(!reportOnce), before)
		reported = true
		if err != nil {'''
assert s.count(a)==1
s=s.replace(a,b)
Path(argv[2]).write_text(s)

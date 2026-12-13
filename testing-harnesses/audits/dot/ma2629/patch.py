from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
once('func pointSyncPrecondition(cfg syncClientConfig, versionGuard bool)', 'func pointSyncPrecondition(cfg syncClientConfig, versionGuard, publicationGuard bool)')
once('''	if !versionGuard {
		exists, etag, err := headSyncDestination(cfg)''','''	if !versionGuard && !publicationGuard {
		exists, etag, err := headSyncDestination(cfg)''')
once('''	if exists && d.VersionID == "" {
		return syncPrecondition{}, errors.New("describe destination: peer omitted its version")
	}
	return syncPrecondition{expectAbsent: !exists, expectedETag: d.ETag, expectedVersion: d.VersionID}, nil''','''	pre := syncPrecondition{expectAbsent: !exists, expectedETag: d.ETag}
	if exists && versionGuard {
		if d.VersionID == "" {
			return syncPrecondition{}, errors.New("describe destination: peer omitted its version")
		}
		pre.expectedVersion = d.VersionID
	}
	if exists && publicationGuard {
		if d.PublicationSequence == 0 {
			return syncPrecondition{}, errors.New("describe destination: peer omitted its publication sequence")
		}
		pre.expectedPublication = d.PublicationSequence
	}
	return pre, nil''')
once('pointSyncPrecondition(cfg, discovery.CommitExpectedVersion)','pointSyncPrecondition(cfg, discovery.CommitExpectedVersion, discovery.CommitExpectedPublication)')
once('''	if exists && !pre.expectAbsent && destDiscovery.CommitExpectedVersion {
		pre.expectedVersion = dst.VersionID
	}
	skip :=''', '''	if exists && !pre.expectAbsent && destDiscovery.CommitExpectedVersion {
		pre.expectedVersion = dst.VersionID
	}
	if exists && !pre.expectAbsent && destDiscovery.CommitExpectedPublication {
		if dst.PublicationSequence == 0 {
			return replicationPlan{}, errors.New("replicate: destination omitted its publication sequence")
		}
		pre.expectedPublication = dst.PublicationSequence
	}
	skip :=''')
once('ExpectedVersion: p.pre.expectedVersion, IfUnchanged: p.pre.ifUnchanged,','ExpectedVersion: p.pre.expectedVersion, ExpectedPublication: p.pre.expectedPublication, IfUnchanged: p.pre.ifUnchanged,')
Path(sys.argv[2]).write_text(s)

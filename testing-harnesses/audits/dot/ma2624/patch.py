from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
a=s.index('func describeSyncDestination(');b=s.index('// syncObjectPath returns',a)
s=s[:a]+'''func describeSyncDestination(cfg syncClientConfig) (exists bool, etag string, id syncIdentity, err error) {
	d, exists, err := readSyncDestinationIdentity(cfg)
	if err != nil || !exists {
		return false, "", syncIdentity{}, err
	}
	return true, d.ETag, descriptorIdentity(d), nil
}

func readSyncDestinationIdentity(cfg syncClientConfig) (d syncObjectDescriptor, exists bool, err error) {
	d, err = requestSyncIdentityDescriptor(cfg, false, false)
	if errors.Is(err, errSyncDescriptorMissing) {
		return syncObjectDescriptor{}, false, nil
	}
	if err != nil {
		return syncObjectDescriptor{}, false, fmt.Errorf("describe destination failed: %w", err)
	}
	if d.Bucket != cfg.Bucket || d.Key != cfg.Key {
		return syncObjectDescriptor{}, false, errors.New("describe destination: descriptor names another object")
	}
	return d, true, nil
}

// pointSyncPrecondition leaves ordinary S3 HEAD/If-Match and old peer
// semantics alone. A peer explicitly advertising the native generation
// check can expose its existing manifest ID through signed native describe.
func pointSyncPrecondition(cfg syncClientConfig, versionGuard bool) (syncPrecondition, error) {
	if !versionGuard {
		exists, etag, err := headSyncDestination(cfg)
		return syncPrecondition{expectAbsent: !exists, expectedETag: etag}, err
	}
	d, exists, err := readSyncDestinationIdentity(cfg)
	if err != nil {
		return syncPrecondition{}, err
	}
	if exists && d.VersionID == "" {
		return syncPrecondition{}, errors.New("describe destination: peer omitted its version")
	}
	return syncPrecondition{expectAbsent: !exists, expectedETag: d.ETag, expectedVersion: d.VersionID}, nil
}

'''+s[b:]
a=s.index('func syncFile(');b=s.index('// finishScannedSyncFile completes',a)
t=s[a:b]
old='exists, etag, herr := headSyncDestination(cfg)'
assert t.count(old)==1
t=t.replace(old,'pre, herr := pointSyncPrecondition(cfg, discovery.CommitExpectedVersion)')
old='\tpre := syncPrecondition{expectAbsent: !exists, expectedETag: etag}\n'
assert t.count(old)==1
s=s[:a]+t.replace(old,'')+s[b:]
a=s.index('func planReplication(');b=s.index('// missingTotals is',a)
t=s[a:b]
old='''	exists, etag, destID, err := describeSyncDestination(cfg.Dest)
	if err != nil {
		return replicationPlan{}, fmt.Errorf("replicate: %w", err)
	}'''
new='''	dst, exists, err := readSyncDestinationIdentity(cfg.Dest)
	if err != nil {
		return replicationPlan{}, fmt.Errorf("replicate: %w", err)
	}
	if exists && destDiscovery.CommitExpectedVersion && dst.VersionID == "" {
		return replicationPlan{}, errors.New("replicate: destination omitted its version")
	}
	etag, destID := dst.ETag, descriptorIdentity(dst)'''
assert t.count(old)==1
t=t.replace(old,new)
old='''	skip := cfg.IfUnchanged && exists && equivalent'''
assert t.count(old)==1
t=t.replace(old,'''	if exists && !pre.expectAbsent && destDiscovery.CommitExpectedVersion {
		pre.expectedVersion = dst.VersionID
	}
'''+old)
s=s[:a]+t+s[b:]
once('Chunks: p.desc.Chunks, ExpectAbsent: p.pre.expectAbsent, ExpectedETag: p.pre.expectedETag, IfUnchanged: p.pre.ifUnchanged,','Chunks: p.desc.Chunks, ExpectAbsent: p.pre.expectAbsent, ExpectedETag: p.pre.expectedETag, ExpectedVersion: p.pre.expectedVersion, IfUnchanged: p.pre.ifUnchanged,')
Path(sys.argv[2]).write_text(s)

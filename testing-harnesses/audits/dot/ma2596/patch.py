from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
once('CommitIfUnchanged  bool `json:"commit_if_unchanged,omitempty"`','CommitIfUnchanged  bool `json:"commit_if_unchanged,omitempty"`\n\tCommitExpectedVersion bool `json:"commit_expected_version,omitempty"`')
once('CommitIfUnchanged: true,','CommitIfUnchanged: true,\n\t\tCommitExpectedVersion: true,')
once('ExpectedETag string                `json:"expected_etag"`','ExpectedETag string                `json:"expected_etag"`\n\tExpectedVersion string `json:"expected_version,omitempty"`')
once('if expectedETag != "" && (!exists || cur.etag != expectedETag) {','if req.ExpectedVersion != "" && (!exists || cur.manifestUUID != req.ExpectedVersion) {\n\t\t\treturn errSyncConflict\n\t\t}\n\t\tif expectedETag != "" && (!exists || cur.etag != expectedETag) {')
a=s.index('type dirSyncJob struct'); b=s.index('// Directory sync windows',a)
t=s[a:b]
assert '\tpre     syncPrecondition' in t
t=t.replace('\tpre     syncPrecondition','\tpre     syncPrecondition\n\tobservedVersion string\n\texpectedVersion string')
s=s[:a]+t+s[b:]
once('w.failed = planDirSyncWindow(w, caps)','w.failed = planDirSyncWindow(w, caps, disc.CommitExpectedVersion)')
once('func planDirSyncWindow(w *dirSyncWindow, caps bulkCaps) error {','func planDirSyncWindow(w *dirSyncWindow, caps bulkCaps, versionGuard bool) error {')
once('job.pre = syncPrecondition{expectedETag: desc.ETag}','''job.pre = syncPrecondition{expectedETag: desc.ETag}
					job.observedVersion = desc.VersionID
					if versionGuard {
						if desc.VersionID == "" {
							job.err, job.done = errors.New("sync: destination omitted its version"), true
							continue
						}
						job.expectedVersion = desc.VersionID
					}''')
once('Metadata: job.cfg.Metadata, Chunks: job.commitChunks(), ExpectAbsent: job.pre.expectAbsent, ExpectedETag: job.pre.expectedETag,','Metadata: job.cfg.Metadata, Chunks: job.commitChunks(), ExpectAbsent: job.pre.expectAbsent, ExpectedETag: job.pre.expectedETag, ExpectedVersion: job.expectedVersion,')
a=s.index('func resolveDirSyncCommit(');b=s.index('// runDirSyncWindow transfers',a)
s=s[:a]+'''func resolveDirSyncCommit(job *dirSyncJob, req syncCommitRequest) error {
	// For existing objects ETags are not unique version identifiers.
	// An older peer does not promise to compare the original generation
	// at its journal commit point, so do not replay an ambiguous write on
	// that peer. A fresh descriptor can still prove the version advanced.
	canReplay := req.ExpectAbsent || req.ExpectedVersion != ""
	if canReplay {
		body, err := json.Marshal(req)
		if err != nil {
			return fmt.Errorf("sync: %w", err)
		}
		resp, out, err := job.cfg.signAndDo(context.Background(), http.MethodPost, zeros3SyncCommitPath, body, map[string]string{"Content-Type": "application/json"})
		if err != nil {
			return fmt.Errorf("sync: commit request failed: %w", err)
		}
		switch resp.StatusCode {
		case http.StatusOK:
			var cr syncCommitResponse
			if err := json.Unmarshal(out, &cr); err != nil || cr.Bucket != req.Bucket || cr.Key != req.Key || cr.VersionID == "" {
				return errors.New("sync: commit response not understood")
			}
			return nil
		case http.StatusPreconditionFailed:
		default:
			return fmt.Errorf("sync: commit failed: status %d: %s", resp.StatusCode, out)
		}
	}
	obj := nativeBatchObject{Bucket: req.Bucket, Key: req.Key}
	items, err := nativeBatchItems(job.cfg, nativeBatchDescribe, []nativeBatchObject{obj})
	if err != nil {
		return fmt.Errorf("sync: describe destination failed: %w", err)
	}
	if desc, err := nativeObjectDescription(items[0], obj); err == nil && desc.VersionID != "" &&
		(req.ExpectAbsent || job.observedVersion != "" && desc.VersionID != job.observedVersion) &&
		desc.ContentType == req.ContentType && maps.Equal(desc.Metadata, req.Metadata) && slices.Equal(desc.Chunks, req.Chunks) {
		return nil
	}
	if !canReplay {
		return errors.New("sync: existing destination commit outcome unknown; peer lacks version-checked replay")
	}
	return fmt.Errorf("sync: %w", errSyncRemoteConflict)
}

'''+s[b:]
Path(sys.argv[2]).write_text(s)

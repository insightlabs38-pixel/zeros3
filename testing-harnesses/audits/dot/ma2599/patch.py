from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
a=s.index('\tmissing, nerr := negotiateSyncMissing',s.index('func syncFile('))
b=s.index('// parseS3URI parses',a)
p=s[a:b]
old='''	pre := syncPrecondition{expectAbsent: !exists, expectedETag: etag}
	if _, cerr := commitSyncObject(cfg, plan, pre); cerr != nil {
		return syncStats{}, fmt.Errorf("sync: %w", cerr)
	}'''
assert p.count(old)==1
p=p.replace(old,'''	if cerr := commit(); cerr != nil {
		return syncStats{}, fmt.Errorf("sync: %w", cerr)
	}''')
# Keep original report and precondition semantics for ordinary sync.
p=p.replace('return syncStats{},','return syncStats{}, nil,').replace('LogicalBytes:         total,','LogicalBytes:         plan.logicalBytes,').replace('BytesAvoided:         total - uploadedBytes,','BytesAvoided:         plan.logicalBytes - uploadedBytes,').replace('return stats, nil','return stats, missing, nil')
s=s[:a]+'''	pre := syncPrecondition{expectAbsent: !exists, expectedETag: etag}
	stats, _, err := finishScannedSyncFile(cfg, discovery, before, plan, func() error {
		_, err := commitSyncObject(cfg, plan, pre)
		return err
	})
	return stats, err
}

// finishScannedSyncFile completes the same plan whose descriptors were
// negotiated. A directory upload retry must not rescan and then charge the
// older plan's sent chunks to a different file version.
func finishScannedSyncFile(cfg syncClientConfig, discovery syncDiscoveryResponse, before os.FileInfo, plan syncPlan, commit func() error) (syncStats, map[string]bool, error) {
'''+p+s[b:]
once('''type syncPrecondition struct {
	expectAbsent bool
	expectedETag string''','''type syncPrecondition struct {
	expectAbsent bool
	expectedETag string
	expectedVersion string''')
once('Chunks: chunks, ExpectAbsent: pre.expectAbsent, ExpectedETag: pre.expectedETag, IfUnchanged: pre.ifUnchanged,','Chunks: chunks, ExpectAbsent: pre.expectAbsent, ExpectedETag: pre.expectedETag, ExpectedVersion: pre.expectedVersion, IfUnchanged: pre.ifUnchanged,')
once('previous = runDirSyncWindow(w, caps, previous)','previous = runDirSyncWindow(w, disc, caps, previous)')
once('func runDirSyncWindow(w *dirSyncWindow, caps bulkCaps, previous map[string]bool) map[string]bool {','func runDirSyncWindow(w *dirSyncWindow, discovery syncDiscoveryResponse, caps bulkCaps, previous map[string]bool) map[string]bool {')
old='''			job.stats, job.err = syncFile(job.cfg)
			job.done = true
			if job.err != nil || job.stats.FellBackToPlainPut {
				continue
			}
			for _, c := range job.ordered {
				if !sent[c.SHA256] {'''
once(old,'''			job.done = true
			now, err := os.Stat(job.cfg.LocalPath)
			if err != nil || now.Size() != job.before.Size() || !now.ModTime().Equal(job.before.ModTime()) {
				job.err = errSyncLocalMutation
				continue
			}
			plan := buildSyncPlan(job.ordered, job.logical)
			pre := job.pre
			pre.expectedVersion = job.expectedVersion
			var missingNow map[string]bool
			job.stats, missingNow, job.err = finishScannedSyncFile(job.cfg, discovery, job.before, plan, func() error {
				_, err := commitSyncObject(job.cfg, plan, pre)
				return err
			})
			if job.err != nil {
				continue
			}
			for _, c := range job.ordered {
				if !sent[c.SHA256] || missingNow[c.SHA256] {''')
Path(sys.argv[2]).write_text(s)

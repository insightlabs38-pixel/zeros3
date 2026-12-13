from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
def part(a,b,fn):
 global s
 i=s.index(a);j=s.index(b,i)
 t=s[i:j];r=fn(t)
 assert r!=t,a
 s=s[:i]+r+s[j:]
def add(t,a,b):
 assert t.count(a)==1,(a,t.count(a))
 return t.replace(a,b)
part('type syncDiscoveryResponse struct','// syncChunkDescriptor unambiguously',lambda t:add(t,'CommitExpectedVersion bool `json:"commit_expected_version,omitempty"`','CommitExpectedVersion bool `json:"commit_expected_version,omitempty"`\n\tCommitExpectedPublication bool `json:"commit_expected_publication,omitempty"`'))
part('type syncObjectDescriptor struct','type syncCommitRequest struct',lambda t:add(t,'VersionID','PublicationSequence uint64 `json:"publication_sequence,string,omitempty"`\n\tVersionID'))
part('type syncCommitRequest struct','type syncCommitResponse struct',lambda t:add(t,'`json:"expected_version,omitempty"`','`json:"expected_version,omitempty"`\n\tExpectedPublication uint64 `json:"expected_publication,string,omitempty"`'))
part('func (srv *Server) handleSyncDescribeObject','// rootRef identifies',lambda t:add(t,'VersionID: entry.manifestUUID,','VersionID: entry.manifestUUID, PublicationSequence: entry.seq,'))
part('func (srv *Server) handleSyncDiscovery','const maxAuthAdvertisedComponents',lambda t:add(t,'CommitExpectedVersion: true,','CommitExpectedVersion: true,\n\t\tCommitExpectedPublication: true,'))
part('func (srv *Server) publishSyncManifest','// errSyncConflict is',lambda t:add(t,'if req.ExpectedVersion != "" &&','''if req.ExpectedPublication != 0 && (!exists || cur.seq != req.ExpectedPublication) {
			return errSyncConflict
		}
		if req.ExpectedVersion != "" &&'''))
part('type syncPrecondition struct','// commitSyncObject performs',lambda t:add(t,'expectedVersion string','expectedVersion string\n\texpectedPublication uint64'))
once('ExpectedVersion: pre.expectedVersion, IfUnchanged: pre.ifUnchanged,','ExpectedVersion: pre.expectedVersion, ExpectedPublication: pre.expectedPublication, IfUnchanged: pre.ifUnchanged,')
part('type dirSyncJob struct','// Directory sync windows',lambda t:add(t,'expectedVersion string','expectedVersion string\n\texpectedPublication uint64'))
once('planDirSyncWindow(w, caps, disc.CommitExpectedVersion)','planDirSyncWindow(w, caps, disc.CommitExpectedVersion, disc.CommitExpectedPublication)')
once('func planDirSyncWindow(w *dirSyncWindow, caps bulkCaps, versionGuard bool)','func planDirSyncWindow(w *dirSyncWindow, caps bulkCaps, versionGuard, publicationGuard bool)')
once('''					job.observedVersion = desc.VersionID
					if versionGuard {''','''					job.observedVersion = desc.VersionID
					if publicationGuard {
						if desc.PublicationSequence == 0 {
							job.err, job.done = errors.New("sync: destination omitted its publication sequence"), true
							continue
						}
						job.expectedPublication = desc.PublicationSequence
					}
					if versionGuard {''')
once('canReplay := req.ExpectAbsent || req.ExpectedVersion != ""','canReplay := req.ExpectAbsent || req.ExpectedPublication != 0')
once('peer lacks version-checked replay','peer lacks publication-checked replay')
once('pre.expectedVersion = job.expectedVersion','pre.expectedVersion = job.expectedVersion\n\t\t\tpre.expectedPublication = job.expectedPublication')
once('ExpectedVersion: job.expectedVersion,','ExpectedVersion: job.expectedVersion, ExpectedPublication: job.expectedPublication,')
Path(sys.argv[2]).write_text(s)

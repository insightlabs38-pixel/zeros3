from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
one('type nativeReplWindow struct {','''type nativeReplBase struct {
	version string
	publication uint64
}

type nativeReplWindow struct {''')
one('''	commitIndex  []int
	want''','''	commitIndex  []int
	observed []nativeReplBase
	want''')
left=s.index('func planNativeReplWindow(')
right=s.index('// runNativeReplWindow',left)
m=s[left:right]
def within(a,b):
 global m
 assert m.count(a)==1,(a,m.count(a))
 m=m.replace(a,b)
within('''		if !commit.ExpectAbsent {''','''		var observed nativeReplBase
		if !commit.ExpectAbsent {''')
within('''			commit.ExpectedETag = previous.ETag''','''			commit.ExpectedETag = previous.ETag
			observed = nativeReplBase{previous.VersionID, previous.PublicationSequence}''')
within('''		w.commitIndex = append(w.commitIndex, i)''','''		w.commitIndex = append(w.commitIndex, i)
		w.observed = append(w.observed, observed)''')
s=s[:left]+m+s[right:]
i=s.index('// runNativeReplWindow')
s=s[:i]+'''var errNativeReplicaOutcomeUnknown = errors.New("replicate: native commit outcome unknown")

// settleNativeReplicaReads compares the original plan with one read-only
// destination observation. It is not a mutation retry.
func settleNativeReplicaReads(items []nativeBatchItem, index int, object nativeBatchObject,
	request syncCommitRequest, before nativeReplBase) (syncCommitResponse, error) {
	var outcome syncCommitResponse
	if index >= len(items) || items[index].Status != http.StatusOK {
		return outcome, errNativeReplicaOutcomeUnknown
	}
	d, err := nativeObjectDescription(items[index], object)
	if err != nil || d.VersionID == "" {
		return outcome, errNativeReplicaOutcomeUnknown
	}
	advanced := before.version != "" && before.version != d.VersionID
	if before.publication != 0 && d.PublicationSequence != 0 {
		advanced = d.PublicationSequence > before.publication
	}
	if !request.ExpectAbsent && !advanced {
		return outcome, errNativeReplicaOutcomeUnknown
	}
	ct := request.ContentType
	if ct == "" { ct = "application/octet-stream" }
	if d.ContentType != ct || !maps.Equal(d.Metadata, request.Metadata) ||
		!slices.Equal(d.Chunks, request.Chunks) ||
		(request.ObjectSHA256 != "" && request.ObjectSHA256 != d.ObjectSHA256) {
		return outcome, errSyncRemoteConflict
	}
	outcome = syncCommitResponse{Bucket:d.Bucket, Key:d.Key, VersionID:d.VersionID, ETag:d.ETag, Size:d.Size}
	return outcome,nil
}

'''+s[i:]
one('''		replies, err := nativeBatchItems(cfg.Dest, nativeBatchCommit, w.commits)
		if err != nil {
			return delivered, err
		}
		credited := make(map[string]bool)
		for i, reply := range replies {
			if reply.Status != http.StatusOK {
				markFailure(w.commitIndex[i], fmt.Errorf("commit status %d: %s", reply.Status, reply.Body))
				continue
			}
			var committed syncCommitResponse
			if err := json.Unmarshal(reply.Body, &committed); err != nil {
				return delivered, err
			}
			request := w.commits[i]
			if committed.Bucket != request.Bucket || committed.Key != request.Key {
				return delivered, errors.New("native commit acknowledged another object")
			}''','''		replies, err := nativeBatchItems(cfg.Dest, nativeBatchCommit, w.commits)
		if errors.Is(err, errNativeBatchSize) {
			return delivered, err // the native server checks the envelope before dispatch
		}
		var described []nativeBatchItem
		var recoveryCalled bool
		credited := make(map[string]bool)
		for i, request := range w.commits {
			var committed syncCommitResponse
			if err == nil && replies[i].Status != http.StatusOK && replies[i].Status != 0 {
				markFailure(w.commitIndex[i], fmt.Errorf("commit status %d: %s", replies[i].Status, replies[i].Body))
				continue
			}
			if err != nil || replies[i].Status == 0 ||
				json.Unmarshal(replies[i].Body, &committed) != nil ||
				committed.Bucket != request.Bucket || committed.Key != request.Key || committed.VersionID == "" {
				if !recoveryCalled {
					objects := make([]nativeBatchObject, len(w.commits))
					for j, k := range w.commitIndex { objects[j] = w.dest[k] }
					described, _ = nativeBatchItems(cfg.Dest, nativeBatchDescribe, objects)
					recoveryCalled = true
				}
				var recoveryErr error
				committed, recoveryErr = settleNativeReplicaReads(described, i, w.dest[w.commitIndex[i]], request, w.observed[i])
				if recoveryErr != nil {
					markFailure(w.commitIndex[i], recoveryErr)
					continue
				}
			}''')
Path(sys.argv[2]).write_text(s)
